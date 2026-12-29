"use client";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import type { FormEvent, ReactNode } from "react";
import { api } from "../../lib/api";
import { errorMessage } from "../../lib/errors";
import { openProvider } from "../../lib/oauth";
import { passwordProblem, safeNext, USERNAME_PATTERN } from "../../lib/validation";
import { signInWithWallet } from "../../lib/wallets";
import type { AuthMethods as Methods } from "../../types";
import { Button, Field, Notice } from "../ui/controls";

type Mode = "sign-in" | "sign-up";
type Form = "email" | "username" | "phone";
const LABELS: Record<Form, string> = { email: "Email", username: "Username", phone: "Phone" };
const VISIBLE = 6;

/** Adds the ways to sign in that the server has enabled around the email form, which always works. */
export function AuthMethods({ mode, next, children }: { mode: Mode; next?: string; children: ReactNode }) {
  const [methods, setMethods] = useState<Methods | null>(null);
  const [form, setForm] = useState<Form>("email");

  // If this fails, email still works and reports any connection problem itself.
  useEffect(() => { api.authMethods().then(setMethods).catch(() => {}); }, []);

  const forms: Form[] = ["email", ...(methods?.username ? ["username" as const] : []), ...(methods?.phone ? ["phone" as const] : [])];
  return <>
    {forms.length > 1 && <div className="auth-switch" role="group" aria-label={mode === "sign-up" ? "Sign up with" : "Sign in with"}>
      {forms.map(id => <button key={id} type="button" aria-pressed={form === id} onClick={() => setForm(id)}>{LABELS[id]}</button>)}
    </div>}
    {form === "email" ? children : form === "username" ? <UsernameForm mode={mode} next={next} /> : <PhoneForm mode={mode} next={next} />}
    {methods && methods.oauth.length + methods.wallets.length > 0 && <Providers methods={methods} next={next} />}
  </>;
}

function Providers({ methods, next }: { methods: Methods; next?: string }) {
  const router = useRouter();
  const [all, setAll] = useState(false);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");

  // A provider and a wallet can share an ID, so the kind is part of the key.
  const options = [
    ...methods.oauth.map(option => ({ ...option, key: `oauth:${option.id}`, open: () => openProvider(option.id, next) })),
    ...methods.wallets.map(option => ({ ...option, key: `wallet:${option.id}`, open: () => signInWithWallet(option.id, option.name).then(() => router.replace(safeNext(next))) })),
  ];
  const shown = all || options.length <= VISIBLE + 1 ? options : options.slice(0, VISIBLE);

  const open = async (option: (typeof options)[number]) => {
    setBusy(option.key);
    setError("");
    try {
      await option.open();
    } catch (reason) {
      setError(errorMessage(reason));
      setBusy("");
    }
  };

  // Coming back with the browser's Back button restores this page as it was, still busy.
  useEffect(() => {
    const restore = (event: PageTransitionEvent) => { if (event.persisted) setBusy(""); };
    window.addEventListener("pageshow", restore);
    return () => window.removeEventListener("pageshow", restore);
  }, []);

  return <section className="auth-providers" aria-label="Other ways to continue">
    <p className="auth-or">or continue with</p>
    <Notice value={error ? { tone: "error", text: error } : null} />
    <div className="auth-grid">
      {shown.map(option => <Button key={option.key} variant="secondary" disabled={busy !== ""} busy={busy === option.key} onClick={() => void open(option)}>{option.name}</Button>)}
    </div>
    {shown.length < options.length && <button type="button" className="auth-more" onClick={() => setAll(true)}>Show {options.length - shown.length} more</button>}
  </section>;
}

function UsernameForm({ mode, next }: { mode: Mode; next?: string }) {
  const router = useRouter();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const isSignUp = mode === "sign-up";

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const problem = isSignUp ? passwordProblem(password) : "";
    setError(problem);
    if (problem) return;
    setBusy(true);
    try {
      await (isSignUp ? api.signUpWithUsername(username, password) : api.signInWithUsername(username, password));
      router.replace(safeNext(next));
    } catch (reason) {
      setError(errorMessage(reason));
      setBusy(false);
    }
  };

  return <form onSubmit={submit}>
    <Field label="Username" hint={isSignUp ? "3–30 letters, digits or underscores, starting with a letter." : undefined} autoComplete="username" autoCapitalize="none" spellCheck={false} required minLength={3} maxLength={30} pattern={USERNAME_PATTERN} title="3–30 letters, digits or underscores, starting with a letter" value={username} onChange={e => setUsername(e.target.value)} />
    <Field label="Password" hint={isSignUp ? "At least 12 characters. Add an email address later so you can reset it." : undefined} type="password" autoComplete={isSignUp ? "new-password" : "current-password"} required value={password} onChange={e => setPassword(e.target.value)} />
    <Notice value={error ? { tone: "error", text: error } : null} />
    <Button type="submit" busy={busy}>{isSignUp ? "Create account" : "Sign in"}</Button>
  </form>;
}

function PhoneForm({ mode, next }: { mode: Mode; next?: string }) {
  const router = useRouter();
  const [phone, setPhone] = useState("");
  const [code, setCode] = useState("");
  const [sent, setSent] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      if (sent) {
        await api.verifyPhoneCode(phone, code);
        router.replace(safeNext(next));
        return;
      }
      await api.requestPhoneCode(phone);
      setSent(true);
    } catch (reason) {
      setError(errorMessage(reason));
    }
    setBusy(false);
  };

  const restart = () => { setSent(false); setCode(""); setError(""); };

  return <form onSubmit={submit}>
    <Field label="Phone number" hint={sent ? undefined : "Include the country code, such as +1 415 555 0123. We'll text you a code."} type="tel" autoComplete="tel" required readOnly={sent} value={phone} onChange={e => setPhone(e.target.value)} />
    {sent && <Field label="Code" hint="6 digits. It works for 10 minutes." inputMode="numeric" autoComplete="one-time-code" pattern="[0-9]{6}" title="6 digits" maxLength={6} required autoFocus value={code} onChange={e => setCode(e.target.value)} />}
    <Notice value={error ? { tone: "error", text: error } : null} />
    <Button type="submit" busy={busy}>{!sent ? "Text me a code" : mode === "sign-up" ? "Create account" : "Sign in"}</Button>
    {sent && <button type="button" className="auth-more" onClick={restart}>Change the number or get a new code</button>}
  </form>;
}
