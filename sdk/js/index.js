export class AuthError extends Error {
  constructor(status, message, payload = undefined) {
    super(message || `Authentication API returned HTTP ${status}`);
    this.name = "AuthError";
    this.status = status;
    this.payload = payload;
  }
}

/** Cookie-based client. Browsers manage HttpOnly cookies; Node keeps the session cookie in memory. */
export class AuthClient {
  constructor({ baseURL, fetchImpl = globalThis.fetch, headers = {} }) {
    if (!baseURL) throw new TypeError("baseURL is required");
    if (typeof fetchImpl !== "function") throw new TypeError("fetch is required");
    this.baseURL = baseURL.replace(/\/+$/, "");
    // Browsers reject the native fetch when it is called as a method of another object.
    this.fetch = (...args) => fetchImpl(...args);
    this.headers = { ...headers };
    this.sessionCookie = undefined;
  }

  async request(method, path, body = undefined) {
    const headers = { Accept: "application/json", ...this.headers };
    if (body !== undefined) headers["Content-Type"] = "application/json";
    if (this.sessionCookie && typeof window === "undefined") headers.Cookie = this.sessionCookie;
    const response = await this.fetch(`${this.baseURL}${path}`, {
      method,
      headers,
      credentials: "include",
      ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    });

    if (typeof window === "undefined") {
      const setCookies = response.headers.getSetCookie?.() ?? [response.headers.get("set-cookie")].filter(Boolean);
      for (const value of setCookies) {
        const pair = value.split(";", 1)[0];
        if (pair.startsWith("session=")) this.sessionCookie = pair;
      }
    }
    if (response.status === 204) return undefined;
    const text = await response.text();
    let payload;
    try { payload = text ? JSON.parse(text) : undefined; } catch { payload = { message: text }; }
    if (!response.ok) throw new AuthError(response.status, payload?.message, payload);
    return payload;
  }

  // BEGIN GENERATED ENDPOINTS: do not edit; run `go run ./cmd/sdkgen` in apps/backend
  signUp(email, password, name = undefined) { return this.request("POST", "/v1/sign-up", { email, password, ...(name === undefined ? {} : { name: name }) }); }
  signIn(email, password) { return this.request("POST", "/v1/sign-in", { email, password }); }
  listAuthMethods() { return this.request("GET", "/v1/auth/methods"); }
  signUpWithUsername(username, password, name = undefined) { return this.request("POST", "/v1/username/sign-up", { username, password, ...(name === undefined ? {} : { name: name }) }); }
  signInWithUsername(username, password) { return this.request("POST", "/v1/username/sign-in", { username, password }); }
  requestPhoneCode(phone) { return this.request("POST", "/v1/phone/code", { phone }); }
  verifyPhoneCode(phone, code, name = undefined) { return this.request("POST", "/v1/phone/verify", { phone, code, ...(name === undefined ? {} : { name: name }) }); }
  startOauth(provider, platform = undefined) { return this.request("POST", `/v1/oauth/${encodeURIComponent(provider)}/start`, { ...(platform === undefined ? {} : { platform: platform }) }); }
  completeOauth(code, verifier) { return this.request("POST", "/v1/oauth/complete", { code, verifier }); }
  createWalletChallenge(wallet, address) { return this.request("POST", "/v1/wallet/challenge", { wallet, address }); }
  verifyWallet(challengeID, signature) { return this.request("POST", "/v1/wallet/verify", { challenge_id: challengeID, signature }); }
  signOut() { return this.request("POST", "/v1/sign-out", {}); }
  me() { return this.request("GET", "/v1/me"); }
  updateMe(name) { return this.request("PATCH", "/v1/me", { name }); }
  deleteAccount(password) { return this.request("DELETE", "/v1/me", { password }); }
  setEmail(email, password = undefined) { return this.request("POST", "/v1/me/email", { email, ...(password === undefined ? {} : { password: password }) }); }
  listSessions() { return this.request("GET", "/v1/sessions"); }
  revokeSession(sessionID) { return this.request("DELETE", `/v1/sessions/${encodeURIComponent(sessionID)}`); }
  requestEmailVerification() { return this.request("POST", "/v1/email/verification", {}); }
  verifyEmail(token) { return this.request("POST", "/v1/email/verification/consume", { token }); }
  requestPasswordReset(email) { return this.request("POST", "/v1/password/reset", { email }); }
  resetPassword(token, password) { return this.request("POST", "/v1/password/reset/consume", { token, password }); }
  listOrganizations() { return this.request("GET", "/v1/organizations"); }
  createOrganization(name, slug) { return this.request("POST", "/v1/organizations", { name, slug }); }
  deleteOrganization(organizationID) { return this.request("DELETE", `/v1/organizations/${encodeURIComponent(organizationID)}`); }
  listMembers(organizationID) { return this.request("GET", `/v1/organizations/${encodeURIComponent(organizationID)}/members`); }
  upsertMember(organizationID, userID, role) { return this.request("PUT", `/v1/organizations/${encodeURIComponent(organizationID)}/members/${encodeURIComponent(userID)}`, { role }); }
  deleteMember(organizationID, userID) { return this.request("DELETE", `/v1/organizations/${encodeURIComponent(organizationID)}/members/${encodeURIComponent(userID)}`); }
  transferOrganization(organizationID, userID, password) { return this.request("POST", `/v1/organizations/${encodeURIComponent(organizationID)}/transfer`, { user_id: userID, password }); }
  listOrganizationInvitations(organizationID) { return this.request("GET", `/v1/organizations/${encodeURIComponent(organizationID)}/invitations`); }
  cancelInvitation(organizationID, userID) { return this.request("DELETE", `/v1/organizations/${encodeURIComponent(organizationID)}/invitations/${encodeURIComponent(userID)}`); }
  listInvitations() { return this.request("GET", "/v1/invitations"); }
  acceptInvitation(organizationID) { return this.request("POST", `/v1/invitations/${encodeURIComponent(organizationID)}/accept`, {}); }
  declineInvitation(organizationID) { return this.request("DELETE", `/v1/invitations/${encodeURIComponent(organizationID)}`); }
  // END GENERATED ENDPOINTS
}
