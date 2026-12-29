import { api } from "./api";
import { safeNext } from "./validation";

const KEY = "arbeiter.oauth";

/** Opens the provider. The verifier stays in this tab, so only this tab can finish the sign-in. */
export async function openProvider(provider: string, next?: string) {
  const { authorization_url, verifier } = await api.startOAuth(provider);
  sessionStorage.setItem(KEY, JSON.stringify({ verifier, next: safeNext(next) }));
  window.location.assign(authorization_url);
}

/** Finishes the sign-in that this tab started and returns the page to open. */
export async function finishProvider(code: string) {
  const saved = sessionStorage.getItem(KEY);
  if (!saved) return null;
  sessionStorage.removeItem(KEY);
  const { verifier, next } = JSON.parse(saved) as { verifier: string; next: string };
  await api.completeOAuth(code, verifier);
  return safeNext(next);
}
