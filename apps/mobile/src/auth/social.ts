import { Linking } from "react-native";
import * as SecureStore from "expo-secure-store";
import { authClient } from "./client";

const VERIFIER_KEY = "arbeiter.oauth.verifier";
/** Must match the API's NATIVE_REDIRECT_URL and the scheme in app.json. */
const REDIRECT = "arbeiter-auth://oauth";

/** Opens the provider in the browser. The verifier is stored because the system may close the app meanwhile. */
export async function openProvider(provider: string) {
  const started = await authClient.startOauth(provider, "native") as { authorization_url: string; verifier: string };
  await SecureStore.setItemAsync(VERIFIER_KEY, started.verifier);
  await Linking.openURL(started.authorization_url);
}

/** Finishes a sign-in from the link that reopened the app. Returns false for unrelated links. */
export async function finishProvider(link: string) {
  if (!link.startsWith(REDIRECT)) return false;
  const verifier = await SecureStore.getItemAsync(VERIFIER_KEY);
  if (!verifier) return false;
  await SecureStore.deleteItemAsync(VERIFIER_KEY);
  const code = /[?&]code=([^&#]+)/.exec(link)?.[1];
  if (!code) throw new Error(/[?&]error=access_denied/.test(link) ? "You cancelled the sign-in." : "The sign-in didn't finish. Try again.");
  await authClient.completeOauth(decodeURIComponent(code), verifier);
  return true;
}
