/** Mirrors ValidPassword in apps/backend/internal/auth/security.go: the limits are in bytes, not characters. */
export function passwordProblem(password: string) {
  const bytes = new TextEncoder().encode(password).length;
  if (bytes < 12) return "Use at least 12 characters.";
  if (bytes > 72) return "Use a shorter password (72 bytes at most).";
  return "";
}

export function slugify(name: string) {
  return name.normalize("NFKD").toLowerCase().replace(/[\u0300-\u036f]/g, "").replace(/[^a-z0-9]+/g, "-").slice(0, 63).replace(/^-+|-+$/g, "");
}

export const SLUG_PATTERN = "[a-z0-9]+(-[a-z0-9]+)*";
export const UUID_PATTERN = "[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}";

/** Mirrors NormalizeUsername in apps/backend/internal/auth/username.go, which also lowercases. */
export const USERNAME_PATTERN = "[a-zA-Z][a-zA-Z0-9_]{2,29}";

/** What to call an account that may have no name or email address. */
export function accountLabel(user: { email: string; username?: string; phone?: string }) {
  return user.email || (user.username ? `@${user.username}` : user.phone ?? "");
}

/** Only same-app dashboard paths are accepted, so a crafted link cannot redirect elsewhere after sign-in. */
export function safeNext(next: string | null | undefined) {
  return next && /^\/dashboard(\/[\w-]+)*$/.test(next) ? next : "/dashboard";
}
