import { createAuthClient } from "./authClient";
import type { Invitation, Member, Organization, PendingInvitation, Role, Session, User } from "../types";

const client = createAuthClient();

/** Typed view of the Go API. The SDK returns `unknown`, so response shapes are declared once, here. */
export const api = {
  signUp: (email: string, password: string, name: string) => client.signUp(email, password, name) as Promise<User>,
  signIn: (email: string, password: string) => client.signIn(email, password) as Promise<User>,
  signOut: () => client.signOut(),
  me: () => client.me() as Promise<User>,
  updateName: (name: string) => client.updateMe(name) as Promise<User>,
  deleteAccount: (password: string) => client.deleteAccount(password),
  requestVerification: () => client.requestEmailVerification(),
  verifyEmail: (token: string) => client.verifyEmail(token),
  requestPasswordReset: (email: string) => client.requestPasswordReset(email),
  resetPassword: (token: string, password: string) => client.resetPassword(token, password),
  sessions: () => client.listSessions() as Promise<Session[]>,
  revokeSession: (id: string) => client.revokeSession(id),
  organizations: () => client.listOrganizations() as Promise<Organization[]>,
  createOrganization: (name: string, slug: string) => client.createOrganization(name, slug) as Promise<Organization>,
  deleteOrganization: (id: string) => client.deleteOrganization(id),
  members: (org: string) => client.listMembers(org) as Promise<Member[]>,
  setMember: (org: string, user: string, role: Exclude<Role, "owner">) => client.upsertMember(org, user, role),
  removeMember: (org: string, user: string) => client.deleteMember(org, user),
  transferOrganization: (org: string, user: string, password: string) => client.transferOrganization(org, user, password),
  pendingInvitations: (org: string) => client.listOrganizationInvitations(org) as Promise<PendingInvitation[]>,
  cancelInvitation: (org: string, user: string) => client.cancelInvitation(org, user),
  invitations: () => client.listInvitations() as Promise<Invitation[]>,
  acceptInvitation: (org: string) => client.acceptInvitation(org),
  declineInvitation: (org: string) => client.declineInvitation(org),
};
