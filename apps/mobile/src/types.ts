export type User = {
  email?: string;
  name?: string;
  email_verified?: boolean;
  username?: string;
  phone?: string;
};

export type SignInForm = "email" | "username" | "phone";

/** The optional ways to sign up that the server has enabled. */
export type AuthMethods = {
  username: boolean;
  phone: boolean;
  oauth: { id: string; name: string }[];
};
