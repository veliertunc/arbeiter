"use client";
import { useState } from "react";
import { api } from "../../lib/api";
import { Button, Notice } from "../ui/controls";
import type { NoticeValue } from "../ui/controls";
import { useSession } from "./SessionProvider";

export function VerificationNotice() {
  const { user, explain } = useSession();
  const [notice, setNotice] = useState<NoticeValue>(null);
  const [busy, setBusy] = useState(false);
  if (user.email_verified) return null;

  const send = async () => {
    setBusy(true);
    try {
      await api.requestVerification();
      setNotice({ tone: "success", text: `Link sent to ${user.email}. It works for 30 minutes.` });
    } catch (reason) {
      setNotice({ tone: "error", text: explain(reason) });
    }
    setBusy(false);
  };

  return <section className="ui-callout">
    <div><b>Your email isn&apos;t verified</b><p>Verify {user.email} to create, join or manage organizations.</p><Notice value={notice} /></div>
    <Button variant="secondary" busy={busy} onClick={() => void send()}>Send verification email</Button>
  </section>;
}
