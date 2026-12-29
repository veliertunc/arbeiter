"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../lib/api";
import { errorMessage } from "../../lib/errors";
import { safeNext } from "../../lib/validation";
import { Button, Field, Notice } from "../ui/controls";
import { AuthMethods } from "./AuthMethods";
import { AuthShell } from "./AuthShell";

export function SignInForm({ next }: { next?: string }) {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api.signIn(email, password);
      router.replace(safeNext(next));
    } catch (reason) {
      setError(errorMessage(reason));
      setBusy(false);
    }
  };

  return <AuthShell title="Sign in" description="Welcome back. Enter your account details." footer={<>New here? <Link href="/sign-up">Create an account</Link></>}>
    <AuthMethods mode="sign-in" next={next}><form onSubmit={submit}>
      <Field label="Email address" type="email" autoComplete="email" required value={email} onChange={e => setEmail(e.target.value)} />
      <Field label="Password" type="password" autoComplete="current-password" required value={password} onChange={e => setPassword(e.target.value)} />
      <Link className="auth-aside" href="/password/forgot">Forgot your password?</Link>
      <Notice value={error ? { tone: "error", text: error } : null} />
      <Button type="submit" busy={busy}>Sign in</Button>
    </form></AuthMethods>
  </AuthShell>;
}
