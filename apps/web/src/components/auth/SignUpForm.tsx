"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../lib/api";
import { errorMessage } from "../../lib/errors";
import { passwordProblem } from "../../lib/validation";
import { Button, Field, Notice } from "../ui/controls";
import { AuthMethods } from "./AuthMethods";
import { AuthShell } from "./AuthShell";

export function SignUpForm() {
  const router = useRouter();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const problem = passwordProblem(password);
    setError(problem);
    if (problem) return;
    setBusy(true);
    try {
      await api.signUp(email, password, name);
    } catch (reason) {
      setError(errorMessage(reason));
      setBusy(false);
      return;
    }
    // The account exists from here on, so a failed automatic sign-in must not invite a second sign-up.
    try {
      await api.signIn(email, password);
      router.replace("/dashboard");
    } catch {
      router.replace("/sign-in");
    }
  };

  return <AuthShell title="Create your account" description="Set up your profile, then create or join an organization." footer={<>Already have an account? <Link href="/sign-in">Sign in</Link></>}>
    <AuthMethods mode="sign-up"><form onSubmit={submit}>
      <Field label="Name (optional)" autoComplete="name" maxLength={100} value={name} onChange={e => setName(e.target.value)} />
      <Field label="Email address" type="email" autoComplete="email" required value={email} onChange={e => setEmail(e.target.value)} />
      <Field label="Password" hint="At least 12 characters." type="password" autoComplete="new-password" required value={password} onChange={e => setPassword(e.target.value)} />
      <Notice value={error ? { tone: "error", text: error } : null} />
      <Button type="submit" busy={busy}>Create account</Button>
    </form></AuthMethods>
  </AuthShell>;
}
