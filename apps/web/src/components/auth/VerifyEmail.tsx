"use client";
import Link from "next/link";
import { useState } from "react";
import { api } from "../../lib/api";
import { errorMessage } from "../../lib/errors";
import { Button, Notice } from "../ui/controls";
import { AuthShell } from "./AuthShell";

/** Confirms on click rather than on load: mail scanners open links, and tokens are single-use. */
export function VerifyEmail({ token }: { token: string }) {
  const [error, setError] = useState(token ? "" : "This link is incomplete. Request a new one from your account page.");
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState(false);

  const verify = async () => {
    setBusy(true);
    setError("");
    try {
      await api.verifyEmail(token);
      setDone(true);
    } catch (reason) {
      setError(errorMessage(reason));
    }
    setBusy(false);
  };

  if (done) return <AuthShell title="Email verified" description="Thanks. Your address is confirmed.">
    <Link className="ui-button primary" href="/dashboard">Go to dashboard</Link>
  </AuthShell>;

  return <AuthShell title="Verify your email" description="Confirm that this address belongs to you." footer={<Link href="/dashboard/account">Go to your account</Link>}>
    <Notice value={error ? { tone: "error", text: error } : null} />
    <Button busy={busy} disabled={!token} onClick={() => void verify()}>Verify email</Button>
  </AuthShell>;
}
