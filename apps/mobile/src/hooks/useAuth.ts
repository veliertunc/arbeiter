import { useEffect, useState } from "react";
import { Linking } from "react-native";
import { AuthError } from "@arbeiter/auth-sdk";
import { authClient, clearStoredSession } from "../auth/client";
import { finishProvider, openProvider } from "../auth/social";
import type { AuthMethods, SignInForm, User } from "../types";

export function useAuth() {
  const [user, setUser] = useState<User | null>(null);
  const [methods, setMethods] = useState<AuthMethods | null>(null);
  const [form, setForm] = useState<SignInForm>("email");
  const [login, setLogin] = useState("");
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [codeSent, setCodeSent] = useState(false);
  const [name, setName] = useState("");
  const [isSignUp, setIsSignUp] = useState(false);
  const [busy, setBusy] = useState(true);
  const [message, setMessage] = useState("");

  const refresh = async () => {
    try {
      setUser(await authClient.me() as User);
    } catch {
      setUser(null);
    }
  };

  const run = async (action: () => Promise<string>) => {
    setBusy(true);
    setMessage("");
    try {
      setMessage(await action());
    } catch (error) {
      setMessage(error instanceof AuthError || (error instanceof Error && !(error instanceof TypeError)) ? error.message : "Could not connect to the authentication service.");
    } finally {
      setBusy(false);
    }
  };

  const openLink = (link?: string | null) => {
    if (!link) return;
    void run(async () => {
      if (!await finishProvider(link)) return "";
      await refresh();
      return "You are signed in.";
    });
  };

  useEffect(() => {
    void refresh().finally(() => setBusy(false));
    void authClient.listAuthMethods().then(value => setMethods(value as AuthMethods)).catch(() => {});
    void Linking.getInitialURL().then(openLink);
    const subscription = Linking.addEventListener("url", ({ url }) => openLink(url));
    return () => subscription.remove();
  }, []);

  const chooseForm = (next: SignInForm) => {
    setForm(next);
    setLogin("");
    setCode("");
    setCodeSent(false);
    setMessage("");
  };

  const submit = () => run(async () => {
    if (form === "phone" && !codeSent) {
      await authClient.requestPhoneCode(login);
      setCodeSent(true);
      return "We texted you a code.";
    }
    const displayName = isSignUp && name ? name : undefined;
    if (form === "phone") await authClient.verifyPhoneCode(login, code, displayName);
    else if (form === "username") await (isSignUp ? authClient.signUpWithUsername(login, password, displayName) : authClient.signInWithUsername(login, password));
    else {
      if (isSignUp) await authClient.signUp(login, password, displayName);
      await authClient.signIn(login, password);
    }
    await refresh();
    setPassword("");
    setCode("");
    setCodeSent(false);
    return isSignUp ? "Your account is ready." : "You are signed in.";
  });

  const openSocial = (provider: string) => run(async () => {
    await openProvider(provider);
    return "Finish signing in in your browser.";
  });

  const signOut = async () => {
    await authClient.signOut();
    await clearStoredSession();
    setUser(null);
    setMessage("You have signed out.");
  };

  return {
    user, methods, form, login, password, code, codeSent, name, isSignUp, busy, message,
    chooseForm, setLogin, setPassword, setCode, setName, setIsSignUp, submit, openSocial, signOut,
  };
}

export type Auth = ReturnType<typeof useAuth>;
