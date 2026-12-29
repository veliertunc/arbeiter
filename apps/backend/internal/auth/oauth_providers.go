package auth

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type profileReader func(ctx context.Context, a *App, p *oauthProvider, token jsonObject) (externalProfile, error)

// oauthProvider describes how one provider differs from plain OAuth 2.0.
type oauthProvider struct {
	id, name          string
	authURL, tokenURL string
	scope             string
	params            map[string]string // extra authorization parameters
	pkce              bool
	basicAuth         bool // send client credentials in the Authorization header
	jsonToken         bool // send the token request as JSON
	idToken           bool // read the profile from the ID token instead of an endpoint
	issuer            string
	idParam           string // name of client_id, when different
	profile           profileReader

	clientID, clientSecret string
	apple                  *appleKey
}

func (p *oauthProvider) clientIDParam() string {
	if p.idParam != "" {
		return p.idParam
	}
	return "client_id"
}

// oauthProviders lists every supported provider in display order. An email is taken only from
// providers that say whether they verified it; people signing in through the others add one later.
func oauthProviders() []*oauthProvider {
	return []*oauthProvider{
		{id: "google", name: "Google", authURL: "https://accounts.google.com/o/oauth2/v2/auth", tokenURL: "https://oauth2.googleapis.com/token", scope: "openid email profile", pkce: true, profile: userInfo("https://openidconnect.googleapis.com/v1/userinfo")},
		{id: "github", name: "GitHub", authURL: "https://github.com/login/oauth/authorize", tokenURL: "https://github.com/login/oauth/access_token", scope: "read:user user:email", pkce: true, profile: githubProfile},
		// Apple has no profile endpoint, and posts the callback because a name or email is requested.
		{id: "apple", name: "Apple", authURL: "https://appleid.apple.com/auth/authorize", tokenURL: "https://appleid.apple.com/auth/token", scope: "name email", params: map[string]string{"response_mode": "form_post"}, idToken: true, issuer: "https://appleid.apple.com"},
		{id: "facebook", name: "Facebook", authURL: "https://www.facebook.com/v27.0/dialog/oauth", tokenURL: "https://graph.facebook.com/v27.0/oauth/access_token", scope: "public_profile", profile: fields("https://graph.facebook.com/v27.0/me?fields=id,name", "", "id", "name")},
		{id: "x", name: "X", authURL: "https://x.com/i/oauth2/authorize", tokenURL: "https://api.x.com/2/oauth2/token", scope: "users.read tweet.read", pkce: true, basicAuth: true, profile: fields("https://api.x.com/2/users/me", "data", "id", "name")},
		// Microsoft's email claim can be set by a tenant's administrator, so it is not a proof.
		{id: "microsoft", name: "Microsoft", authURL: "https://login.microsoftonline.com/common/oauth2/v2.0/authorize", tokenURL: "https://login.microsoftonline.com/common/oauth2/v2.0/token", scope: "openid profile", pkce: true, profile: fields("https://graph.microsoft.com/oidc/userinfo", "", "sub", "name")},
		{id: "linkedin", name: "LinkedIn", authURL: "https://www.linkedin.com/oauth/v2/authorization", tokenURL: "https://www.linkedin.com/oauth/v2/accessToken", scope: "openid profile email", profile: userInfo("https://api.linkedin.com/v2/userinfo")},
		{id: "dropbox", name: "Dropbox", authURL: "https://www.dropbox.com/oauth2/authorize", tokenURL: "https://api.dropboxapi.com/oauth2/token", scope: "openid profile email", pkce: true, profile: dropboxProfile},
		{id: "discord", name: "Discord", authURL: "https://discord.com/oauth2/authorize", tokenURL: "https://discord.com/api/oauth2/token", scope: "identify email", pkce: true, profile: discordProfile},
		{id: "twitch", name: "Twitch", authURL: "https://id.twitch.tv/oauth2/authorize", tokenURL: "https://id.twitch.tv/oauth2/token", scope: "openid user:read:email", params: map[string]string{"claims": `{"userinfo":{"email":null,"email_verified":null,"preferred_username":null}}`}, pkce: true, profile: userInfo("https://id.twitch.tv/oauth2/userinfo")},
		{id: "tiktok", name: "TikTok", authURL: "https://www.tiktok.com/v2/auth/authorize/", tokenURL: "https://open.tiktokapis.com/v2/oauth/token/", scope: "user.info.basic", idParam: "client_key", profile: tiktokProfile},
		{id: "gitlab", name: "GitLab", authURL: "https://gitlab.com/oauth/authorize", tokenURL: "https://gitlab.com/oauth/token", scope: "openid profile email", pkce: true, profile: userInfo("https://gitlab.com/oauth/userinfo")},
		{id: "huggingface", name: "Hugging Face", authURL: "https://huggingface.co/oauth/authorize", tokenURL: "https://huggingface.co/oauth/token", scope: "openid profile email", pkce: true, profile: userInfo("https://huggingface.co/oauth/userinfo")},
		{id: "slack", name: "Slack", authURL: "https://slack.com/openid/connect/authorize", tokenURL: "https://slack.com/api/openid.connect.token", scope: "openid profile email", profile: userInfo("https://slack.com/api/openid.connect.userInfo")},
		{id: "linear", name: "Linear", authURL: "https://linear.app/oauth/authorize", tokenURL: "https://api.linear.app/oauth/token", scope: "read", pkce: true, profile: linearProfile},
		{id: "atlassian", name: "Atlassian", authURL: "https://auth.atlassian.com/authorize", tokenURL: "https://auth.atlassian.com/oauth/token", scope: "read:me", params: map[string]string{"audience": "api.atlassian.com", "prompt": "consent"}, profile: fields("https://api.atlassian.com/me", "", "account_id", "name")},
		{id: "bitbucket", name: "Bitbucket", authURL: "https://bitbucket.org/site/oauth2/authorize", tokenURL: "https://bitbucket.org/site/oauth2/access_token", scope: "account email", basicAuth: true, profile: bitbucketProfile},
		{id: "hubspot", name: "HubSpot", authURL: "https://app.hubspot.com/oauth/authorize", tokenURL: "https://api.hubspot.com/oauth/2026-09/token", scope: "oauth", profile: hubspotProfile},
		{id: "coinbase", name: "Coinbase", authURL: "https://login.coinbase.com/oauth2/auth", tokenURL: "https://login.coinbase.com/oauth2/token", scope: "wallet:user:read", pkce: true, profile: fields("https://api.coinbase.com/v2/user", "data", "id", "name")},
		{id: "notion", name: "Notion", authURL: "https://api.notion.com/v1/oauth/authorize", tokenURL: "https://api.notion.com/v1/oauth/token", params: map[string]string{"owner": "user"}, basicAuth: true, jsonToken: true, profile: notionProfile},
		{id: "box", name: "Box", authURL: "https://account.box.com/api/oauth2/authorize", tokenURL: "https://api.box.com/oauth2/token", profile: fields("https://api.box.com/2.0/users/me", "", "id", "name")},
		{id: "line", name: "LINE", authURL: "https://access.line.me/oauth2/v2.1/authorize", tokenURL: "https://api.line.me/oauth2/v2.1/token", scope: "openid profile", pkce: true, profile: userInfo("https://api.line.me/oauth2/v2.1/userinfo")},
		{id: "xero", name: "Xero", authURL: "https://login.xero.com/identity/connect/authorize", tokenURL: "https://identity.xero.com/connect/token", scope: "openid profile email", pkce: true, basicAuth: true, profile: userInfo("https://identity.xero.com/connect/userinfo")},
		{id: "vercel", name: "Vercel", authURL: "https://vercel.com/oauth/authorize", tokenURL: "https://api.vercel.com/login/oauth/token", scope: "openid profile email", pkce: true, profile: userInfo("https://api.vercel.com/login/oauth/userinfo")},
		{id: "agentid", name: "AgentID", authURL: "https://auth.agentid.com/v0/authorize", tokenURL: "https://auth.agentid.com/v0/token", scope: "openid profile email", pkce: true, basicAuth: true, profile: userInfo("https://auth.agentid.com/v0/userinfo")},
	}
}

// loadOAuth returns the providers whose credentials are set, as OAUTH_<ID>_CLIENT_ID and _CLIENT_SECRET.
func loadOAuth() ([]*oauthProvider, error) {
	var out []*oauthProvider
	for _, p := range oauthProviders() {
		prefix := "OAUTH_" + strings.ToUpper(p.id) + "_"
		p.clientID = env(prefix + "CLIENT_ID")
		if p.id == "apple" {
			key, err := loadAppleKey(prefix)
			if err != nil {
				return nil, err
			}
			if (key == nil) != (p.clientID == "") {
				return nil, fmt.Errorf("%[1]sCLIENT_ID, %[1]sTEAM_ID, %[1]sKEY_ID, and %[1]sPRIVATE_KEY must be set together", prefix)
			}
			p.apple = key
		} else {
			p.clientSecret = env(prefix + "CLIENT_SECRET")
			if (p.clientSecret == "") != (p.clientID == "") {
				return nil, fmt.Errorf("%[1]sCLIENT_ID and %[1]sCLIENT_SECRET must be set together", prefix)
			}
		}
		if p.clientID != "" {
			out = append(out, p)
		}
	}
	return out, nil
}

// call requests a provider's API with the signed-in person's access token.
func (a *App) call(ctx context.Context, token jsonObject, method, address, contentType, body string) (jsonObject, error) {
	req, err := newRequest(ctx, method, address, contentType, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token.text("access_token"))
	return a.fetchJSON(req)
}

func verifiedEmail(o jsonObject, emailKey, flagKey string) string {
	if o.is(flagKey) {
		return o.text(emailKey)
	}
	return ""
}

func oidcProfile(claims jsonObject) externalProfile {
	name := claims.text("name")
	if name == "" {
		name = strings.TrimSpace(claims.text("given_name") + " " + claims.text("family_name"))
	}
	if name == "" {
		name = claims.text("preferred_username")
	}
	return externalProfile{subject: claims.text("sub"), email: verifiedEmail(claims, "email", "email_verified"), name: name}
}

// userInfo reads an OpenID Connect userinfo endpoint.
func userInfo(address string) profileReader {
	return func(ctx context.Context, a *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
		claims, err := a.call(ctx, token, "GET", address, "", "")
		return oidcProfile(claims), err
	}
}

// fields reads an account ID and name from a JSON endpoint, inside the wrapper object if one is given.
func fields(address, wrapper, id, name string) profileReader {
	return func(ctx context.Context, a *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
		user, err := a.call(ctx, token, "GET", address, "", "")
		if wrapper != "" {
			user = user.object(wrapper)
		}
		return externalProfile{subject: user.text(id), name: user.text(name)}, err
	}
}

func githubProfile(ctx context.Context, a *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
	user, err := a.call(ctx, token, "GET", "https://api.github.com/user", "", "")
	if err != nil {
		return externalProfile{}, err
	}
	emails, err := a.call(ctx, token, "GET", "https://api.github.com/user/emails", "", "")
	if err != nil {
		return externalProfile{}, err
	}
	p := externalProfile{subject: user.text("id"), name: user.text("name")}
	if p.name == "" {
		p.name = user.text("login")
	}
	for _, email := range emails.list("items") {
		if email.is("primary") {
			p.email = verifiedEmail(email, "email", "verified")
		}
	}
	return p, nil
}

func bitbucketProfile(ctx context.Context, a *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
	user, err := a.call(ctx, token, "GET", "https://api.bitbucket.org/2.0/user", "", "")
	if err != nil {
		return externalProfile{}, err
	}
	emails, err := a.call(ctx, token, "GET", "https://api.bitbucket.org/2.0/user/emails", "", "")
	if err != nil {
		return externalProfile{}, err
	}
	p := externalProfile{subject: user.text("uuid"), name: user.text("display_name")}
	for _, email := range emails.list("values") {
		if email.is("is_primary") {
			p.email = verifiedEmail(email, "email", "is_confirmed")
		}
	}
	return p, nil
}

func dropboxProfile(ctx context.Context, a *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
	claims, err := a.call(ctx, token, "POST", "https://api.dropboxapi.com/2/openid/userinfo", "", "")
	return oidcProfile(claims), err
}

func discordProfile(ctx context.Context, a *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
	user, err := a.call(ctx, token, "GET", "https://discord.com/api/users/@me", "", "")
	p := externalProfile{subject: user.text("id"), email: verifiedEmail(user, "email", "verified"), name: user.text("global_name")}
	if p.name == "" {
		p.name = user.text("username")
	}
	return p, err
}

func tiktokProfile(ctx context.Context, a *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
	res, err := a.call(ctx, token, "GET", "https://open.tiktokapis.com/v2/user/info/?fields=open_id,display_name", "", "")
	user := res.object("data").object("user")
	return externalProfile{subject: user.text("open_id"), name: user.text("display_name")}, err
}

func linearProfile(ctx context.Context, a *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
	res, err := a.call(ctx, token, "POST", "https://api.linear.app/graphql", "application/json", `{"query":"{ viewer { id name } }"}`)
	viewer := res.object("data").object("viewer")
	return externalProfile{subject: viewer.text("id"), name: viewer.text("name")}, err
}

// hubspotProfile asks HubSpot who the token belongs to. HubSpot has no profile endpoint and shares no name.
func hubspotProfile(ctx context.Context, a *App, p *oauthProvider, token jsonObject) (externalProfile, error) {
	form := url.Values{"client_id": {p.clientID}, "client_secret": {p.clientSecret}, "token": {token.text("access_token")}, "token_type_hint": {"access_token"}}
	req, err := newRequest(ctx, "POST", "https://api.hubspot.com/oauth/2026-09/token/introspect", "application/x-www-form-urlencoded", form.Encode())
	if err != nil {
		return externalProfile{}, err
	}
	info, err := a.fetchJSON(req)
	if err == nil && !info.is("active") {
		err = errors.New("token is not active")
	}
	return externalProfile{subject: info.text("user_id")}, err
}

// notionProfile uses the token response, which already names the person who authorized the app.
func notionProfile(_ context.Context, _ *App, _ *oauthProvider, token jsonObject) (externalProfile, error) {
	user := token.object("owner").object("user")
	return externalProfile{subject: user.text("id"), name: user.text("name")}, nil
}
