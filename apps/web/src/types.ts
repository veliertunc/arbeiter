export type User = {
  id: string;
  /** Empty for accounts that signed up without an email address. */
  email: string;
  name?: string;
  email_verified: boolean;
  username?: string;
  phone?: string;
  has_password: boolean;
};

export type AuthOption = { id: string; name: string };

/** The optional ways to sign up that the server has enabled. */
export type AuthMethods = {
  username: boolean;
  phone: boolean;
  oauth: AuthOption[];
  wallets: AuthOption[];
};

export type Session = {
  id: string;
  created_at: string;
  expires_at: string;
  revoked: boolean;
  current: boolean;
};

export type Role = "owner" | "admin" | "member";

export type Organization = {
  id: string;
  name: string;
  slug: string;
  role: Role;
};

/** An invitation addressed to the signed-in user. */
export type Invitation = {
  organization_id: string;
  name: string;
  slug: string;
  role: Exclude<Role, "owner">;
  expires_at: string;
};

/** An invitation as the organization sees it. The person's details stay hidden until they accept. */
export type PendingInvitation = {
  user_id: string;
  role: Exclude<Role, "owner">;
  expires_at: string;
};

export type Member = {
  id: string;
  email: string;
  name: string;
  role: Role;
  email_verified: boolean;
};
