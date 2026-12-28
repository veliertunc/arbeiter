"use client";
import Link from "next/link";
import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../lib/api";
import { errorMessage } from "../../lib/errors";
import { passwordProblem } from "../../lib/validation";
import { Button, Field, Notice } from "../ui/controls";
import { AuthShell } from "./AuthShell";

export function ResetPasswordForm({ token }: { token: string }) {
  const [password, setPassword] = useState("");
  const [repeat, setRepeat] = useState("");
  const [error, setError] = useState(token ? "" : "This link is incomplete. Request a new one.");
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const problem = passwordProblem(password) || (password === repeat ? "" : "The passwords don't match.");
    setError(problem);
    if (problem) return;
    setBusy(true);
    try {
      await api.resetPassword(token, password);
      setDone(true);
    } catch (reason) {
      setError(errorMessage(reason));
    }
    setBusy(false);
  };

  if (done) return <AuthShell title="Password updated" description="You've been signed out on every device. Sign in with your new password.">
    <Link className="ui-button primary" href="/sign-in">Sign in</Link>
  </AuthShell>;

  return <AuthShell title="Choose a new password" description="This signs you out on every device." footer={<Link href="/password/forgot">Request a new link</Link>}>
    <form onSubmit={submit}>
      <Field label="New password" hint="At least 12 characters." type="password" autoComplete="new-password" required value={password} onChange={e => setPassword(e.target.value)} />
      <Field label="Repeat new password" type="password" autoComplete="new-password" required value={repeat} onChange={e => setRepeat(e.target.value)} />
      <Notice value={error ? { tone: "error", text: error } : null} />
      <Button type="submit" busy={busy} disabled={!token}>Update password</Button>
    </form>
  </AuthShell>;
}
