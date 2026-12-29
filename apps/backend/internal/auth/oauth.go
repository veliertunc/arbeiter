package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Social sign-in runs in three steps:
//
//  1. start returns the provider's address and a verifier that only the calling client knows.
//  2. The provider redirects to callback, which checks the account with the provider and
//     redirects to the app with a one-time code.
//  3. complete trades the code and the verifier for a session.
//
// Because step 3 needs both values, a leaked redirect cannot be used by someone else, and nobody
// can be signed in to an attacker's account by following a prepared link.
const (
	oauthFlowLifetime = 10 * time.Minute
	oauthCodeLifetime = 2 * time.Minute
)

type startOAuthRequest struct {
	// "native" finishes in the mobile app instead of the web app.
	Platform string `json:"platform,omitempty"`
}

type completeOAuthRequest struct {
	Code     string `json:"code"`
	Verifier string `json:"verifier"`
}

// derive makes a per-flow secret from the state, so that it does not have to be stored.
func (a *App) derive(purpose, state string) string {
	mac := hmac.New(sha256.New, a.tokenKey)
	mac.Write([]byte(purpose + "|" + state))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (a *App) oauthProvider(id string) *oauthProvider {
	for _, p := range a.methods.oauth {
		if p.id == id {
			return p
		}
	}
	return nil
}

func (a *App) oauthRedirectURI(p *oauthProvider) string {
	return a.methods.publicURL + "/v1/oauth/" + p.id + "/callback"
}

func (a *App) startOAuth(w http.ResponseWriter, r *http.Request) {
	var in startOAuthRequest
	if !decode(w, r, &in) {
		return
	}
	p := a.oauthProvider(r.PathValue("provider"))
	if p == nil {
		writeJSON(w, 404, message{"sign-in provider is not enabled"})
		return
	}
	native := in.Platform == "native"
	if in.Platform != "" && !native || native && a.methods.nativeURL == "" {
		writeJSON(w, 400, message{"platform is not supported"})
		return
	}
	state, err := randomToken(32)
	verifier, err2 := randomToken(32)
	if err = errors.Join(err, err2); err == nil {
		_, err = a.db.ExecContext(r.Context(), `INSERT INTO oauth_flows(state_hash,provider,verifier_hash,native,expires_at) VALUES($1,$2,$3,$4,$5)`, a.hash(state), p.id, a.hash(verifier), native, time.Now().Add(oauthFlowLifetime))
	}
	if err != nil {
		a.log.Error("start oauth", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	query := url.Values{"response_type": {"code"}, "redirect_uri": {a.oauthRedirectURI(p)}, "state": {state}}
	query.Set(p.clientIDParam(), p.clientID)
	if p.scope != "" {
		query.Set("scope", p.scope)
	}
	if p.pkce {
		challenge := sha256.Sum256([]byte(a.derive("pkce", state)))
		query.Set("code_challenge", base64.RawURLEncoding.EncodeToString(challenge[:]))
		query.Set("code_challenge_method", "S256")
	}
	if p.idToken {
		query.Set("nonce", a.derive("nonce", state))
	}
	for key, value := range p.params {
		query.Set(key, value)
	}
	writeJSON(w, 200, map[string]string{"authorization_url": p.authURL + "?" + query.Encode(), "verifier": verifier})
}

func isOAuthCallback(path string) bool {
	return strings.HasPrefix(path, "/v1/oauth/") && strings.HasSuffix(path, "/callback")
}

// oauthCallback receives the browser back from a provider. Apple posts a form; the rest use GET.
func (a *App) oauthCallback(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	params := r.URL.Query()
	if r.Method == http.MethodPost {
		if r.ParseForm() != nil {
			writeJSON(w, 400, message{"invalid request"})
			return
		}
		params = r.PostForm
	}
	p := a.oauthProvider(r.PathValue("provider"))
	if p == nil {
		writeJSON(w, 404, message{"sign-in provider is not enabled"})
		return
	}
	state := params.Get("state")
	var native bool
	// Claiming the state makes each callback single-use.
	err := a.db.QueryRowContext(r.Context(), `UPDATE oauth_flows SET claimed_at=now() WHERE state_hash=$1 AND provider=$2 AND claimed_at IS NULL AND expires_at>now() RETURNING native`, a.hash(state), p.id).Scan(&native)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			a.log.Error("claim oauth flow", "error", err)
		}
		a.finishOAuth(w, r, false, "error", "expired")
		return
	}
	if params.Get("error") != "" || params.Get("code") == "" {
		reason := "provider_error"
		if e := params.Get("error"); e == "access_denied" || e == "user_cancelled_authorize" || e == "user_cancelled_login" || e == "user_cancelled_authorize_request" {
			reason = "access_denied"
		}
		a.finishOAuth(w, r, native, "error", reason)
		return
	}
	profile, err := a.fetchProfile(r.Context(), p, params.Get("code"), state)
	if err != nil {
		a.log.Error("oauth sign-in failed", "provider", p.id, "error", err)
		a.finishOAuth(w, r, native, "error", "provider_error")
		return
	}
	if profile.name == "" && p.id == "apple" {
		profile.name = appleName(params.Get("user"))
	}
	if email, e := NormalizeEmail(profile.email); e == nil {
		profile.email = email
	} else {
		profile.email = ""
	}
	code, err := randomToken(32)
	if err == nil {
		_, err = a.db.ExecContext(r.Context(), `UPDATE oauth_flows SET code_hash=$1,subject=$2,email=$3,name=$4,expires_at=$5 WHERE state_hash=$6`, a.hash(code), profile.subject, profile.email, displayName(profile.name), time.Now().Add(oauthCodeLifetime), a.hash(state))
	}
	if err != nil {
		a.log.Error("store oauth profile", "error", err)
		a.finishOAuth(w, r, native, "error", "provider_error")
		return
	}
	a.finishOAuth(w, r, native, "code", code)
}

func (a *App) finishOAuth(w http.ResponseWriter, r *http.Request, native bool, key, value string) {
	target := a.origin + "/oauth/callback"
	if native && a.methods.nativeURL != "" {
		target = a.methods.nativeURL
	}
	http.Redirect(w, r, target+"?"+url.Values{key: {value}}.Encode(), http.StatusSeeOther)
}

func (a *App) completeOAuth(w http.ResponseWriter, r *http.Request) {
	var in completeOAuthRequest
	if !decode(w, r, &in) {
		return
	}
	var provider string
	var p externalProfile
	err := a.db.QueryRowContext(r.Context(), `DELETE FROM oauth_flows WHERE code_hash=$1 AND verifier_hash=$2 AND expires_at>now() RETURNING provider,subject,email,name`, a.hash(in.Code), a.hash(in.Verifier)).Scan(&provider, &p.subject, &p.email, &p.name)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, 400, message{"invalid or expired sign-in; start again"})
		return
	}
	if err != nil {
		a.log.Error("complete oauth", "error", err)
		writeJSON(w, 500, message{"internal error"})
		return
	}
	a.signInExternal(w, r, provider, p)
}

// fetchProfile redeems the authorization code and reads who signed in.
func (a *App) fetchProfile(ctx context.Context, p *oauthProvider, code, state string) (externalProfile, error) {
	secret := p.clientSecret
	if p.apple != nil {
		var err error
		if secret, err = p.apple.clientSecret(p.clientID, time.Now()); err != nil {
			return externalProfile{}, err
		}
	}
	fields := map[string]string{"grant_type": "authorization_code", "code": code, "redirect_uri": a.oauthRedirectURI(p)}
	if p.pkce {
		fields["code_verifier"] = a.derive("pkce", state)
	}
	if !p.basicAuth {
		fields[p.clientIDParam()] = p.clientID
		fields["client_secret"] = secret
	}
	var req *http.Request
	var err error
	if p.jsonToken {
		body, _ := json.Marshal(fields)
		req, err = newRequest(ctx, "POST", p.tokenURL, "application/json", string(body))
	} else {
		form := url.Values{}
		for key, value := range fields {
			form.Set(key, value)
		}
		req, err = newRequest(ctx, "POST", p.tokenURL, "application/x-www-form-urlencoded", form.Encode())
	}
	if err != nil {
		return externalProfile{}, err
	}
	if p.basicAuth {
		req.SetBasicAuth(p.clientID, secret)
	}
	token, err := a.fetchJSON(req)
	if err != nil {
		return externalProfile{}, fmt.Errorf("token request: %w", err)
	}
	// Some providers report a failed exchange with status 200.
	if token.text("access_token") == "" {
		return externalProfile{}, fmt.Errorf("token request: no access token (%.100s)", token.text("error"))
	}
	var profile externalProfile
	if p.idToken {
		profile, err = idTokenProfile(token.text("id_token"), p.issuer, p.clientID, a.derive("nonce", state), time.Now())
	} else {
		profile, err = p.profile(ctx, a, p, token)
	}
	if err != nil {
		return externalProfile{}, fmt.Errorf("profile: %w", err)
	}
	if profile.subject == "" {
		return externalProfile{}, errors.New("profile has no account ID")
	}
	return profile, nil
}

// jsonObject reads loosely typed provider responses.
type jsonObject map[string]any

func (o jsonObject) text(key string) string {
	switch v := o[key].(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	}
	return ""
}

func (o jsonObject) object(key string) jsonObject {
	v, _ := o[key].(map[string]any)
	return v
}

func (o jsonObject) list(key string) []jsonObject {
	items, _ := o[key].([]any)
	var out []jsonObject
	for _, item := range items {
		if v, ok := item.(map[string]any); ok {
			out = append(out, v)
		}
	}
	return out
}

// is reports a true flag. Apple sends booleans as strings.
func (o jsonObject) is(key string) bool { return o[key] == true || o[key] == "true" }

func newRequest(ctx context.Context, method, address, contentType, body string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "auth-platform")
	return req, nil
}

// fetchJSON sends a request and decodes the response. A top-level array is returned as "items".
func (a *App) fetchJSON(req *http.Request) (jsonObject, error) {
	res, err := a.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s returned HTTP %d", req.URL.Host, res.StatusCode)
	}
	d := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
	d.UseNumber()
	var value any
	if err = d.Decode(&value); err != nil {
		return nil, fmt.Errorf("%s returned invalid JSON", req.URL.Host)
	}
	switch v := value.(type) {
	case map[string]any:
		return v, nil
	case []any:
		return jsonObject{"items": v}, nil
	}
	return nil, fmt.Errorf("%s returned unexpected JSON", req.URL.Host)
}
