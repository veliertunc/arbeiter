import { AuthError } from "@arbeiter/auth-sdk";
import { WalletError } from "./wallets";

/** The API also answers 401 for a wrong password, so the status alone does not mean the session ended. */
export function isSessionExpired(error: unknown) {
  return error instanceof AuthError && error.status === 401 && error.message === "authentication required";
}

export function errorMessage(error: unknown) {
  if (error instanceof WalletError) return error.message;
  if (!(error instanceof AuthError)) return "Can't reach the authentication API. Check that it is running, then try again.";
  if (error.status === 429) return "Too many attempts. Wait a few minutes, then try again.";
  if (error.status >= 500 && error.message === "internal error") return "Something went wrong on the server. Try again.";
  return error.message.charAt(0).toUpperCase() + error.message.slice(1) + ".";
}
