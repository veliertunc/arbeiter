package auth

import (
	"context"
	"net/http"
	"time"
)

// Endpoint describes one API operation. The router and the language SDKs are both built from
// it, so after changing this table or a request struct, run `go run ./cmd/sdkgen`.
type Endpoint struct {
	Method string
	Path   string
	// Name is the SDK method name in snake_case; each SDK converts it to its own convention.
	Name string
	Doc  string
	// Body is a zero value of the request struct the handler decodes, or nil without a body.
	// `omitempty` marks an SDK argument as optional; `sdk:"-"` leaves the field out of the SDKs.
	Body any
}

type route struct {
	Endpoint
	handler http.HandlerFunc
}

// emptyBody is sent by operations that need no input but are still JSON requests.
type emptyBody struct{}

type signUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name,omitempty"`
}

type signInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	// Accepted and ignored, for clients that post the sign-up form here.
	Name string `json:"name,omitempty" sdk:"-"`
}

type updateMeRequest struct {
	Name string `json:"name"`
}

type passwordRequest struct {
	Password string `json:"password"`
}

type tokenRequest struct {
	Token string `json:"token"`
}

type emailRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type organizationRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type membershipRequest struct {
	// Optional echo of the user ID in the path.
	UserID string `json:"user_id,omitempty" sdk:"-"`
	Role   string `json:"role"`
}

type transferRequest struct {
	UserID   string `json:"user_id"`
	Password string `json:"password"`
}

func (a *App) routes() []route {
	return []route{
		{Endpoint{"POST", "/v1/sign-up", "sign_up", "Create an account.", signUpRequest{}}, a.signUp},
		{Endpoint{"POST", "/v1/sign-in", "sign_in", "Authenticate and create a session.", signInRequest{}}, a.signIn},
		{Endpoint{"GET", "/v1/auth/methods", "list_auth_methods", "List the optional sign-up methods this server has enabled.", nil}, a.listAuthMethods},
		{Endpoint{"POST", "/v1/username/sign-up", "sign_up_with_username", "Create an account with a username and sign in.", usernameSignUpRequest{}}, a.signUpWithUsername},
		{Endpoint{"POST", "/v1/username/sign-in", "sign_in_with_username", "Sign in with a username.", usernameSignInRequest{}}, a.signInWithUsername},
		{Endpoint{"POST", "/v1/phone/code", "request_phone_code", "Text a sign-in code to a phone number.", phoneRequest{}}, a.requestPhoneCode},
		{Endpoint{"POST", "/v1/phone/verify", "verify_phone_code", "Sign in with a texted code, creating the account the first time.", phoneCodeRequest{}}, a.verifyPhoneCode},
		{Endpoint{"POST", "/v1/oauth/{provider}/start", "start_oauth", "Start a social sign-in and get the address to open.", startOAuthRequest{}}, a.startOAuth},
		{Endpoint{"POST", "/v1/oauth/complete", "complete_oauth", "Finish a social sign-in, creating the account the first time.", completeOAuthRequest{}}, a.completeOAuth},
		{Endpoint{"POST", "/v1/wallet/challenge", "create_wallet_challenge", "Get the message a wallet must sign.", walletChallengeRequest{}}, a.createWalletChallenge},
		{Endpoint{"POST", "/v1/wallet/verify", "verify_wallet", "Sign in with a signed wallet message, creating the account the first time.", walletVerifyRequest{}}, a.verifyWallet},
		{Endpoint{"POST", "/v1/sign-out", "sign_out", "Revoke the current session.", emptyBody{}}, a.authenticated(a.signOut)},
		{Endpoint{"GET", "/v1/me", "me", "Read the current user.", nil}, a.authenticated(a.me)},
		{Endpoint{"PATCH", "/v1/me", "update_me", "Update the current profile.", updateMeRequest{}}, a.authenticated(a.updateMe)},
		{Endpoint{"DELETE", "/v1/me", "delete_account", "Delete the account after confirming the password, which is empty for accounts without one.", passwordRequest{}}, a.authenticated(a.deleteAccount)},
		{Endpoint{"POST", "/v1/me/email", "set_email", "Set the email address of an account that has not verified one, and send a verification email.", setEmailRequest{}}, a.authenticated(a.setEmail)},
		{Endpoint{"GET", "/v1/sessions", "list_sessions", "List the current user's sessions.", nil}, a.authenticated(a.listSessions)},
		{Endpoint{"DELETE", "/v1/sessions/{session}", "revoke_session", "Revoke a session.", nil}, a.authenticated(a.revokeSession)},
		{Endpoint{"POST", "/v1/email/verification", "request_email_verification", "Send a verification email.", emptyBody{}}, a.authenticated(a.requestVerification)},
		{Endpoint{"POST", "/v1/email/verification/consume", "verify_email", "Verify an email address with the emailed token.", tokenRequest{}}, a.consumeVerification},
		{Endpoint{"POST", "/v1/password/reset", "request_password_reset", "Send a password reset email.", emailRequest{}}, a.requestReset},
		{Endpoint{"POST", "/v1/password/reset/consume", "reset_password", "Set a new password with the emailed token.", resetPasswordRequest{}}, a.consumeReset},
		{Endpoint{"GET", "/v1/organizations", "list_organizations", "List the current user's organizations.", nil}, a.authenticated(a.listOrgs)},
		{Endpoint{"POST", "/v1/organizations", "create_organization", "Create an organization owned by the current user.", organizationRequest{}}, a.verified(a.createOrg)},
		{Endpoint{"DELETE", "/v1/organizations/{org}", "delete_organization", "Delete an organization (owner only).", nil}, a.verified(a.deleteOrg)},
		{Endpoint{"GET", "/v1/organizations/{org}/members", "list_members", "List an organization's members.", nil}, a.verified(a.listMembers)},
		{Endpoint{"PUT", "/v1/organizations/{org}/members/{user}", "upsert_member", "Change a member's role (200), or invite a user who is not a member yet (202).", membershipRequest{}}, a.verified(a.putMember)},
		{Endpoint{"DELETE", "/v1/organizations/{org}/members/{user}", "delete_member", "Remove a member. Pass the current user's ID to leave.", nil}, a.authenticated(a.deleteMember)},
		{Endpoint{"POST", "/v1/organizations/{org}/transfer", "transfer_organization", "Make another member the owner (owner only, password required).", transferRequest{}}, a.verified(a.transferOrg)},
		{Endpoint{"GET", "/v1/organizations/{org}/invitations", "list_organization_invitations", "List an organization's pending invitations (admin or owner).", nil}, a.verified(a.listOrgInvitations)},
		{Endpoint{"DELETE", "/v1/organizations/{org}/invitations/{user}", "cancel_invitation", "Cancel a pending invitation.", nil}, a.verified(a.cancelInvitation)},
		{Endpoint{"GET", "/v1/invitations", "list_invitations", "List invitations addressed to the current user.", nil}, a.authenticated(a.listInvitations)},
		{Endpoint{"POST", "/v1/invitations/{org}/accept", "accept_invitation", "Accept an invitation.", emptyBody{}}, a.verified(a.acceptInvitation)},
		{Endpoint{"DELETE", "/v1/invitations/{org}", "decline_invitation", "Decline an invitation.", nil}, a.authenticated(a.declineInvitation)},
	}
}

// Endpoints lists every operation the SDKs expose.
func Endpoints() []Endpoint {
	var out []Endpoint
	for _, r := range (&App{}).routes() {
		out = append(out, r.Endpoint)
	}
	return out
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, c := context.WithTimeout(r.Context(), 2*time.Second)
		defer c()
		if e := a.db.PingContext(ctx); e != nil {
			writeJSON(w, 503, message{"unavailable"})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /v1/oauth/{provider}/callback", a.oauthCallback)
	mux.HandleFunc("POST /v1/oauth/{provider}/callback", a.oauthCallback)
	for _, r := range a.routes() {
		mux.HandleFunc(r.Method+" "+r.Path, r.handler)
	}
	return a.middleware(mux)
}
