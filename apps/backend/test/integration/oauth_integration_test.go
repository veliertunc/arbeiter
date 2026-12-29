package integration

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// provider describes the fake side of one OAuth provider: its answers by URL, and the resulting user.
type provider struct {
	id          string
	host        string // of the authorization page
	token       string // token response; empty for a plain access token
	answers     map[string]string
	email, name string
	pkce, basic bool
}

const oidcAda = `{"sub":"1","email":"ada@example.test","email_verified":true,"name":"Ada"}`

var providers = []provider{
	{id: "google", host: "accounts.google.com", answers: map[string]string{"https://openidconnect.googleapis.com/v1/userinfo": oidcAda}, email: "ada@example.test", name: "Ada", pkce: true},
	{id: "github", host: "github.com", answers: map[string]string{"https://api.github.com/user": `{"id":12345678901,"login":"ada","name":null}`, "https://api.github.com/user/emails": `[{"email":"old@example.test","primary":false,"verified":true},{"email":"ada@example.test","primary":true,"verified":true}]`}, email: "ada@example.test", name: "ada", pkce: true},
	{id: "facebook", host: "www.facebook.com", answers: map[string]string{"https://graph.facebook.com/v27.0/me?fields=id,name": `{"id":"1","name":"Ada"}`}, name: "Ada"},
	{id: "x", host: "x.com", answers: map[string]string{"https://api.x.com/2/users/me": `{"data":{"id":"1","name":"Ada","username":"ada"}}`}, name: "Ada", pkce: true, basic: true},
	{id: "microsoft", host: "login.microsoftonline.com", answers: map[string]string{"https://graph.microsoft.com/oidc/userinfo": `{"sub":"1","name":"Ada","email":"spoofed@example.test"}`}, name: "Ada", pkce: true},
	{id: "linkedin", host: "www.linkedin.com", answers: map[string]string{"https://api.linkedin.com/v2/userinfo": oidcAda}, email: "ada@example.test", name: "Ada"},
	{id: "dropbox", host: "www.dropbox.com", answers: map[string]string{"https://api.dropboxapi.com/2/openid/userinfo": `{"sub":"1","email":"ada@example.test","email_verified":true,"given_name":"Ada","family_name":"L"}`}, email: "ada@example.test", name: "Ada L", pkce: true},
	{id: "discord", host: "discord.com", answers: map[string]string{"https://discord.com/api/users/@me": `{"id":"1","username":"ada","global_name":"Ada","email":"ada@example.test","verified":true}`}, email: "ada@example.test", name: "Ada", pkce: true},
	{id: "twitch", host: "id.twitch.tv", answers: map[string]string{"https://id.twitch.tv/oauth2/userinfo": `{"sub":"1","email":"ada@example.test","email_verified":true,"preferred_username":"ada"}`}, email: "ada@example.test", name: "ada", pkce: true},
	{id: "tiktok", host: "www.tiktok.com", answers: map[string]string{"https://open.tiktokapis.com/v2/user/info/?fields=open_id,display_name": `{"data":{"user":{"open_id":"1","display_name":"Ada"}},"error":{"code":"ok"}}`}, name: "Ada"},
	{id: "gitlab", host: "gitlab.com", answers: map[string]string{"https://gitlab.com/oauth/userinfo": oidcAda}, email: "ada@example.test", name: "Ada", pkce: true},
	{id: "huggingface", host: "huggingface.co", answers: map[string]string{"https://huggingface.co/oauth/userinfo": `{"sub":"1","email":"ada@example.test","email_verified":false,"name":"Ada"}`}, name: "Ada", pkce: true},
	{id: "slack", host: "slack.com", answers: map[string]string{"https://slack.com/api/openid.connect.userInfo": `{"ok":true,"sub":"1","email":"ada@example.test","email_verified":true,"name":"Ada"}`}, email: "ada@example.test", name: "Ada"},
	{id: "linear", host: "linear.app", answers: map[string]string{"https://api.linear.app/graphql": `{"data":{"viewer":{"id":"1","name":"Ada"}}}`}, name: "Ada", pkce: true},
	{id: "atlassian", host: "auth.atlassian.com", answers: map[string]string{"https://api.atlassian.com/me": `{"account_id":"1","name":"Ada","email":"ada@example.test"}`}, name: "Ada"},
	{id: "bitbucket", host: "bitbucket.org", answers: map[string]string{"https://api.bitbucket.org/2.0/user": `{"uuid":"{1}","display_name":"Ada"}`, "https://api.bitbucket.org/2.0/user/emails": `{"values":[{"email":"ada@example.test","is_primary":true,"is_confirmed":true}]}`}, email: "ada@example.test", name: "Ada", basic: true},
	{id: "hubspot", host: "app.hubspot.com", answers: map[string]string{"https://api.hubspot.com/oauth/2026-09/token/introspect": `{"active":true,"user_id":42,"hub_id":7}`}},
	{id: "coinbase", host: "login.coinbase.com", answers: map[string]string{"https://api.coinbase.com/v2/user": `{"data":{"id":"1","name":"Ada"}}`}, name: "Ada", pkce: true},
	{id: "notion", host: "api.notion.com", token: `{"access_token":"at","owner":{"type":"user","user":{"id":"1","name":"Ada","person":{"email":"ada@example.test"}}}}`, name: "Ada", basic: true},
	{id: "box", host: "account.box.com", answers: map[string]string{"https://api.box.com/2.0/users/me": `{"id":"1","name":"Ada","login":"ada@example.test"}`}, name: "Ada"},
	{id: "line", host: "access.line.me", answers: map[string]string{"https://api.line.me/oauth2/v2.1/userinfo": `{"sub":"1","name":"Ada"}`}, name: "Ada", pkce: true},
	{id: "xero", host: "login.xero.com", answers: map[string]string{"https://identity.xero.com/connect/userinfo": `{"sub":"1","given_name":"Ada","family_name":"L","email":"ada@example.test"}`}, name: "Ada L", pkce: true, basic: true},
	{id: "vercel", host: "vercel.com", answers: map[string]string{"https://api.vercel.com/login/oauth/userinfo": `{"sub":"1","name":"Ada","email":"ada@example.test"}`}, name: "Ada", pkce: true},
	{id: "agentid", host: "auth.agentid.com", answers: map[string]string{"https://auth.agentid.com/v0/userinfo": oidcAda}, email: "ada@example.test", name: "Ada", pkce: true, basic: true},
}

func oauthSettings(ids ...string) map[string]string {
	settings := map[string]string{"PUBLIC_API_URL": "https://api.example.test"}
	for _, id := range ids {
		settings["OAUTH_"+strings.ToUpper(id)+"_CLIENT_ID"] = "client-" + id
		settings["OAUTH_"+strings.ToUpper(id)+"_CLIENT_SECRET"] = "secret-" + id
	}
	return settings
}

type startedFlow struct {
	verifier string
	query    url.Values
	host     string
}

func startOAuth(t *testing.T, server *httptest.Server, id, body, ip string) startedFlow {
	t.Helper()
	res := callFromIP(t, server, "POST", "/v1/oauth/"+id+"/start", body, ip)
	expect(t, "start "+id, res, 200)
	started := object(t, res)
	address, err := url.Parse(started["authorization_url"].(string))
	if err != nil {
		t.Fatal(err)
	}
	return startedFlow{started["verifier"].(string), address.Query(), address.Host}
}

// callback plays the browser returning from the provider and reports where the API sends it.
func callback(t *testing.T, server *httptest.Server, method, id string, params url.Values, ip string) *url.URL {
	t.Helper()
	address, body := server.URL+"/v1/oauth/"+id+"/callback", io.Reader(nil)
	if method == "GET" {
		address += "?" + params.Encode()
	} else {
		body = strings.NewReader(params.Encode())
	}
	req, _ := http.NewRequest(method, address, body)
	req.Header.Set("X-Forwarded-For", ip)
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", "https://appleid.apple.com")
	}
	res, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	target, err := res.Location()
	if res.StatusCode != http.StatusSeeOther || err != nil {
		t.Fatalf("callback %s: status=%d", id, res.StatusCode)
	}
	return target
}

func TestEveryOAuthProvider(t *testing.T) {
	var ids []string
	for _, p := range providers {
		ids = append(ids, p.id)
	}
	var active provider
	var redeemed url.Values
	outside := roundTrip(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		if redeemed == nil {
			redeemed = url.Values{}
			if r.Header.Get("Content-Type") == "application/json" {
				var values map[string]string
				_ = json.Unmarshal(body, &values)
				for key, value := range values {
					redeemed.Set(key, value)
				}
			} else {
				redeemed, _ = url.ParseQuery(string(body))
			}
			if id, secret, ok := r.BasicAuth(); ok {
				redeemed.Set("basic", id+":"+secret)
			}
			if active.token != "" {
				return reply(200, active.token), nil
			}
			return reply(200, `{"access_token":"at","token_type":"bearer"}`), nil
		}
		answer, ok := active.answers[r.URL.String()]
		if !ok {
			t.Errorf("%s: unexpected request to %s", active.id, r.URL)
			return reply(404, `{}`), nil
		}
		if active.id != "hubspot" && r.Header.Get("Authorization") != "Bearer at" {
			t.Errorf("%s: profile request without the access token", active.id)
		}
		return reply(200, answer), nil
	})
	withConfiguredApp(t, oauthSettings(ids...), outside, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		if listed := object(t, call(t, server, "GET", "/v1/auth/methods", ""))["oauth"].([]any); len(listed) != len(providers) {
			t.Fatalf("listed %d providers, want %d", len(listed), len(providers))
		}
		for i, p := range providers {
			ip := fmt.Sprintf("192.0.2.%d", i+1)
			t.Run(p.id, func(t *testing.T) {
				// Several fakes share one email, which only one account may hold.
				if _, err := db.Exec(`DELETE FROM users`); err != nil {
					t.Fatal(err)
				}
				var id any
				for _, status := range []int{201, 200} {
					active, redeemed = p, nil
					flow := startOAuth(t, server, p.id, `{}`, ip)
					clientParam := "client_id"
					if p.id == "tiktok" {
						clientParam = "client_key"
					}
					if flow.host != p.host || flow.query.Get(clientParam) != "client-"+p.id || flow.query.Get("redirect_uri") != "https://api.example.test/v1/oauth/"+p.id+"/callback" {
						t.Fatalf("authorization request: %s %v", flow.host, flow.query)
					}
					target := callback(t, server, "GET", p.id, url.Values{"state": {flow.query.Get("state")}, "code": {"provider-code"}}, ip)
					if target.Host != "localhost:3000" || target.Path != "/oauth/callback" || target.Query().Get("code") == "" {
						t.Fatalf("redirected to %s", target)
					}
					if redeemed.Get("code") != "provider-code" || redeemed.Get("grant_type") != "authorization_code" {
						t.Fatalf("token request: %v", redeemed)
					}
					if p.basic != (redeemed.Get("basic") == "client-"+p.id+":secret-"+p.id) || p.basic == (redeemed.Get("client_secret") == "secret-"+p.id) {
						t.Fatalf("client authentication: %v", redeemed)
					}
					sum := sha256.Sum256([]byte(redeemed.Get("code_verifier")))
					if p.pkce != (flow.query.Get("code_challenge") == base64.RawURLEncoding.EncodeToString(sum[:])) {
						t.Fatal("PKCE verifier does not match the challenge")
					}
					res := callFromIP(t, server, "POST", "/v1/oauth/complete", jsonBody("code", target.Query().Get("code"), "verifier", flow.verifier), ip)
					expect(t, "complete", res, status)
					sessionCookie(t, res)
					user := object(t, res)
					if name, _ := user["name"].(string); user["email"] != p.email || user["email_verified"] != (p.email != "") || name != p.name {
						t.Fatalf("user=%v", user)
					}
					if id != nil && id != user["id"] {
						t.Fatal("the second sign-in opened another account")
					}
					id = user["id"]
				}
			})
		}
	})
}

func TestOAuthFlowProtection(t *testing.T) {
	profile, status := oidcAda, 200
	outside := roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "oauth2.googleapis.com" {
			return reply(status, `{"access_token":"at"}`), nil
		}
		return reply(200, profile), nil
	})
	settings := oauthSettings("google")
	settings["NATIVE_REDIRECT_URL"] = "arbeiter-auth://oauth"
	withConfiguredApp(t, settings, outside, func(t *testing.T, db *sql.DB, server *httptest.Server) {
		run := func(ip string) (startedFlow, string) {
			t.Helper()
			flow := startOAuth(t, server, "google", `{}`, ip)
			return flow, callback(t, server, "GET", "google", url.Values{"state": {flow.query.Get("state")}, "code": {"c"}}, ip).Query().Get("code")
		}
		complete := func(code, verifier, ip string) apiResponse {
			return callFromIP(t, server, "POST", "/v1/oauth/complete", jsonBody("code", code, "verifier", verifier), ip)
		}
		reason := func(params url.Values, ip string) string {
			t.Helper()
			return callback(t, server, "GET", "google", params, ip).Query().Get("error")
		}

		// Someone else's unverified registration must not capture, or be captured by, this sign-in.
		signUp(t, server, "ada@example.test", memberPassword)
		flow, code := run("192.0.2.1")
		expect(t, "email already used", complete(code, flow.verifier, "192.0.2.1"), 409)
		profile = `{"sub":"1","email":"other@example.test","email_verified":true}`

		flow, code = run("192.0.2.2")
		attacker := startOAuth(t, server, "google", `{}`, "192.0.2.2")
		expect(t, "code with another client's verifier", complete(code, attacker.verifier, "192.0.2.2"), 400)
		expect(t, "complete", complete(code, flow.verifier, "192.0.2.2"), 201)
		expect(t, "code reuse", complete(code, flow.verifier, "192.0.2.2"), 400)
		if got := reason(url.Values{"state": {flow.query.Get("state")}, "code": {"c"}}, "192.0.2.2"); got != "expired" {
			t.Fatalf("state reuse: %q", got)
		}
		if got := reason(url.Values{"state": {"made-up"}, "code": {"c"}}, "192.0.2.3"); got != "expired" {
			t.Fatalf("unknown state: %q", got)
		}
		flow = startOAuth(t, server, "google", `{}`, "192.0.2.3")
		if got := reason(url.Values{"state": {flow.query.Get("state")}, "error": {"access_denied"}}, "192.0.2.3"); got != "access_denied" {
			t.Fatalf("denied: %q", got)
		}
		flow = startOAuth(t, server, "google", `{}`, "192.0.2.3")
		if _, err := db.Exec(`UPDATE oauth_flows SET expires_at=now()-interval '1 second'`); err != nil {
			t.Fatal(err)
		}
		if got := reason(url.Values{"state": {flow.query.Get("state")}, "code": {"c"}}, "192.0.2.3"); got != "expired" {
			t.Fatalf("expired state: %q", got)
		}
		status = 400
		flow = startOAuth(t, server, "google", `{}`, "192.0.2.3")
		if got := reason(url.Values{"state": {flow.query.Get("state")}, "code": {"c"}}, "192.0.2.3"); got != "provider_error" {
			t.Fatalf("rejected code: %q", got)
		}
		status = 200

		expect(t, "unknown platform", callFromIP(t, server, "POST", "/v1/oauth/google/start", `{"platform":"https://evil.test"}`, "192.0.2.4"), 400)
		flow = startOAuth(t, server, "google", `{"platform":"native"}`, "192.0.2.4")
		if target := callback(t, server, "GET", "google", url.Values{"state": {flow.query.Get("state")}, "code": {"c"}}, "192.0.2.4"); target.Scheme != "arbeiter-auth" || target.Host != "oauth" || target.Query().Get("code") == "" {
			t.Fatalf("native redirect: %s", target)
		}

		// Deleting the account releases the social account for a new sign-up.
		flow, code = run("192.0.2.5")
		res := complete(code, flow.verifier, "192.0.2.5")
		expect(t, "sign in", res, 200)
		expect(t, "delete", call(t, server, "DELETE", "/v1/me", `{"password":""}`, sessionCookie(t, res)), 204)
		flow, code = run("192.0.2.5")
		expect(t, "sign up again", complete(code, flow.verifier, "192.0.2.5"), 201)
	})
}

func TestAppleSignIn(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	settings := map[string]string{
		"PUBLIC_API_URL":        "https://api.example.test",
		"OAUTH_APPLE_CLIENT_ID": "test.example.web", "OAUTH_APPLE_TEAM_ID": "TEAM", "OAUTH_APPLE_KEY_ID": "KEY",
		"OAUTH_APPLE_PRIVATE_KEY": strings.ReplaceAll(string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), "\n", `\n`),
	}
	var claims map[string]any
	outside := roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://appleid.apple.com/auth/token" {
			t.Errorf("unexpected request to %s", r.URL)
		}
		_ = r.ParseForm()
		parts := strings.Split(r.PostForm.Get("client_secret"), ".")
		signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
		digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		if len(signature) != 64 || !ecdsa.Verify(&key.PublicKey, digest[:], new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
			t.Error("client secret is not signed with the configured key")
		}
		payload, _ := json.Marshal(claims)
		return reply(200, `{"access_token":"at","id_token":"e30.`+base64.RawURLEncoding.EncodeToString(payload)+`.sig"}`), nil
	})
	withConfiguredApp(t, settings, outside, func(t *testing.T, _ *sql.DB, server *httptest.Server) {
		attempt := func(change func(map[string]any)) (startedFlow, *url.URL) {
			t.Helper()
			flow := startOAuth(t, server, "apple", `{}`, "")
			if flow.query.Get("response_mode") != "form_post" {
				t.Fatalf("authorization request: %v", flow.query)
			}
			claims = map[string]any{"iss": "https://appleid.apple.com", "aud": "test.example.web", "sub": "001.a", "email": "ada@example.test", "email_verified": "true", "nonce": flow.query.Get("nonce"), "exp": time.Now().Add(time.Minute).Unix()}
			change(claims)
			return flow, callback(t, server, "POST", "apple", url.Values{"state": {flow.query.Get("state")}, "code": {"c"}, "user": {`{"name":{"firstName":"Ada","lastName":"L"}}`}}, "192.0.2.1")
		}
		for name, value := range map[string]any{"nonce": "other", "aud": "other", "iss": "https://evil.test", "exp": time.Now().Add(-time.Minute).Unix()} {
			if _, target := attempt(func(c map[string]any) { c[name] = value }); target.Query().Get("error") != "provider_error" {
				t.Fatalf("ID token with a wrong %s was accepted", name)
			}
		}
		flow, target := attempt(func(map[string]any) {})
		res := call(t, server, "POST", "/v1/oauth/complete", jsonBody("code", target.Query().Get("code"), "verifier", flow.verifier))
		expect(t, "complete", res, 201)
		if user := object(t, res); user["name"] != "Ada L" || user["email"] != "ada@example.test" || user["email_verified"] != true {
			t.Fatalf("user=%v", user)
		}
	})
}
