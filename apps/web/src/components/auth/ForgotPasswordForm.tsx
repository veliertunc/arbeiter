"use client";
import Link from "next/link";
import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../lib/api";
import { errorMessage } from "../../lib/errors";
import { Button, Field, Notice } from "../ui/controls";
import type { NoticeValue } from "../ui/controls";
import { AuthShell } from "./AuthShell";

export function ForgotPasswordForm() {
  const [email, setEmail] = useState("");
  const [notice, setNotice] = useState<NoticeValue>(null);
  const [busy, setBusy] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api.requestPasswordReset(email);
      setNotice({ tone: "success", text: "If that account exists, a reset link is on its way. It works for 30 minutes." });
    } catch (reason) {
      setNotice({ tone: "error", text: errorMessage(reason) });
    }
    setBusy(false);
  };

  return <AuthShell title="Reset your password" description="We'll email you a link to choose a new one." footer={<Link href="/sign-in">Back to sign in</Link>}>
    <form onSubmit={submit}>
      <Field label="Email address" type="email" autoComplete="email" required value={email} onChange={e => setEmail(e.target.value)} />
      <Notice value={notice} />
      <Button type="submit" busy={busy}>Email me a link</Button>
    </form>
  </AuthShell>;
}
