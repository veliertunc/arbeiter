package auth

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
)

// signUpMethods holds the optional ways to sign up. Email and password are always available.
type signUpMethods struct {
	username  bool
	sms       *smsSender
	oauth     []*oauthProvider // configured providers, in display order
	wallets   []walletProvider
	publicURL string // address providers redirect to
	nativeURL string // where the mobile app receives finished OAuth sign-ins
	baseRPC   string
}

func env(key string) string { return strings.TrimSpace(os.Getenv(key)) }

func loadSignUpMethods(origin string, development bool) (signUpMethods, error) {
	m := signUpMethods{username: strings.EqualFold(env("USERNAME_SIGN_UP"), "true"), baseRPC: env("BASE_RPC_URL"), nativeURL: env("NATIVE_REDIRECT_URL")}
	var err error
	if m.sms, err = loadSMS(); err != nil {
		return m, err
	}
	if m.oauth, err = loadOAuth(); err != nil {
		return m, err
	}
	if m.wallets, err = loadWallets(); err != nil {
		return m, err
	}
	if len(m.oauth) > 0 {
		m.publicURL = strings.TrimRight(env("PUBLIC_API_URL"), "/")
		if !webURL(m.publicURL, development) {
			return m, fmt.Errorf("PUBLIC_API_URL must be the API's public https address when an OAuth provider is configured")
		}
	}
	if m.nativeURL != "" {
		if u, e := url.Parse(m.nativeURL); e != nil || u.Scheme == "" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.Scheme == "http" {
			return m, fmt.Errorf("NATIVE_REDIRECT_URL must be an app link such as arbeiter-auth://oauth")
		}
	}
	if (len(m.oauth) > 0 || len(m.wallets) > 0) && !webURL(origin, development) {
		return m, fmt.Errorf("APP_ORIGIN is required for OAuth providers and wallets")
	}
	needsRPC := slices.ContainsFunc(m.wallets, func(p walletProvider) bool { return p.ID == "base" })
	if needsRPC && m.baseRPC == "" || m.baseRPC != "" && !webURL(m.baseRPC, development) {
		return m, fmt.Errorf("BASE_RPC_URL must be an https JSON-RPC address; the base wallet needs it")
	}
	return m, nil
}

func webURL(raw string, allowHTTP bool) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Host != "" && u.User == nil && (u.Scheme == "https" || allowHTTP && u.Scheme == "http")
}

type methodInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (a *App) listAuthMethods(w http.ResponseWriter, _ *http.Request) {
	out := struct {
		Username bool         `json:"username"`
		Phone    bool         `json:"phone"`
		OAuth    []methodInfo `json:"oauth"`
		Wallets  []methodInfo `json:"wallets"`
	}{a.methods.username, a.methods.sms != nil, []methodInfo{}, []methodInfo{}}
	for _, p := range a.methods.oauth {
		out.OAuth = append(out.OAuth, methodInfo{p.id, p.name})
	}
	for _, p := range a.methods.wallets {
		out.Wallets = append(out.Wallets, p.methodInfo)
	}
	writeJSON(w, 200, out)
}
