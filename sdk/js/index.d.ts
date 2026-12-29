export type AuthResult = unknown;

export class AuthError extends Error {
  status: number;
  payload?: AuthResult;
  constructor(status: number, message?: string, payload?: AuthResult);
}

export interface AuthClientOptions {
  baseURL: string;
  fetchImpl?: typeof fetch;
  headers?: Record<string, string>;
}

/** Cookie-session client for the Arbeiter Auth API. Reuse one instance per browser session. */
export class AuthClient {
  constructor(options: AuthClientOptions);
  request(method: string, path: string, body?: unknown): Promise<AuthResult | undefined>;

  // BEGIN GENERATED ENDPOINTS: do not edit; run `go run ./cmd/sdkgen` in apps/backend
  /** Create an account. */
  signUp(email: string, password: string, name?: string): Promise<AuthResult | undefined>;
  /** Authenticate and create a session. */
  signIn(email: string, password: string): Promise<AuthResult | undefined>;
  /** List the optional sign-up methods this server has enabled. */
  listAuthMethods(): Promise<AuthResult | undefined>;
  /** Create an account with a username and sign in. */
  signUpWithUsername(username: string, password: string, name?: string): Promise<AuthResult | undefined>;
  /** Sign in with a username. */
  signInWithUsername(username: string, password: string): Promise<AuthResult | undefined>;
  /** Text a sign-in code to a phone number. */
  requestPhoneCode(phone: string): Promise<AuthResult | undefined>;
  /** Sign in with a texted code, creating the account the first time. */
  verifyPhoneCode(phone: string, code: string, name?: string): Promise<AuthResult | undefined>;
  /** Start a social sign-in and get the address to open. */
  startOauth(provider: string, platform?: string): Promise<AuthResult | undefined>;
  /** Finish a social sign-in, creating the account the first time. */
  completeOauth(code: string, verifier: string): Promise<AuthResult | undefined>;
  /** Get the message a wallet must sign. */
  createWalletChallenge(wallet: string, address: string): Promise<AuthResult | undefined>;
  /** Sign in with a signed wallet message, creating the account the first time. */
  verifyWallet(challengeID: string, signature: string): Promise<AuthResult | undefined>;
  /** Revoke the current session. */
  signOut(): Promise<AuthResult | undefined>;
  /** Read the current user. */
  me(): Promise<AuthResult | undefined>;
  /** Update the current profile. */
  updateMe(name: string): Promise<AuthResult | undefined>;
  /** Delete the account after confirming the password, which is empty for accounts without one. */
  deleteAccount(password: string): Promise<AuthResult | undefined>;
  /** Set the email address of an account that has not verified one, and send a verification email. */
  setEmail(email: string, password?: string): Promise<AuthResult | undefined>;
  /** List the current user's sessions. */
  listSessions(): Promise<AuthResult | undefined>;
  /** Revoke a session. */
  revokeSession(sessionID: string): Promise<AuthResult | undefined>;
  /** Send a verification email. */
  requestEmailVerification(): Promise<AuthResult | undefined>;
  /** Verify an email address with the emailed token. */
  verifyEmail(token: string): Promise<AuthResult | undefined>;
  /** Send a password reset email. */
  requestPasswordReset(email: string): Promise<AuthResult | undefined>;
  /** Set a new password with the emailed token. */
  resetPassword(token: string, password: string): Promise<AuthResult | undefined>;
  /** List the current user's organizations. */
  listOrganizations(): Promise<AuthResult | undefined>;
  /** Create an organization owned by the current user. */
  createOrganization(name: string, slug: string): Promise<AuthResult | undefined>;
  /** Delete an organization (owner only). */
  deleteOrganization(organizationID: string): Promise<AuthResult | undefined>;
  /** List an organization's members. */
  listMembers(organizationID: string): Promise<AuthResult | undefined>;
  /** Change a member's role (200), or invite a user who is not a member yet (202). */
  upsertMember(organizationID: string, userID: string, role: string): Promise<AuthResult | undefined>;
  /** Remove a member. Pass the current user's ID to leave. */
  deleteMember(organizationID: string, userID: string): Promise<AuthResult | undefined>;
  /** Make another member the owner (owner only, password required). */
  transferOrganization(organizationID: string, userID: string, password: string): Promise<AuthResult | undefined>;
  /** List an organization's pending invitations (admin or owner). */
  listOrganizationInvitations(organizationID: string): Promise<AuthResult | undefined>;
  /** Cancel a pending invitation. */
  cancelInvitation(organizationID: string, userID: string): Promise<AuthResult | undefined>;
  /** List invitations addressed to the current user. */
  listInvitations(): Promise<AuthResult | undefined>;
  /** Accept an invitation. */
  acceptInvitation(organizationID: string): Promise<AuthResult | undefined>;
  /** Decline an invitation. */
  declineInvitation(organizationID: string): Promise<AuthResult | undefined>;
  // END GENERATED ENDPOINTS
}
