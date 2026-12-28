"use client";
import { useRouter } from "next/navigation";
import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../lib/api";
import { Button, Field, Notice, PageTitle, Panel } from "../ui/controls";
import type { NoticeValue } from "../ui/controls";
import { useSession } from "./SessionProvider";
import { VerificationNotice } from "./VerificationNotice";

export function Account() {
  return <>
    <PageTitle title="Account">Your profile, password and account data.</PageTitle>
    <VerificationNotice />
    <Profile />
    <Password />
    <DeleteAccount />
  </>;
}

function Profile() {
  const { user, setUser, explain } = useSession();
  const [name, setName] = useState(user.name ?? "");
  const [notice, setNotice] = useState<NoticeValue>(null);
  const [busy, setBusy] = useState(false);

  const save = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    try {
      setUser(await api.updateName(name));
      setNotice({ tone: "success", text: "Profile saved." });
    } catch (reason) {
      setNotice({ tone: "error", text: explain(reason) });
    }
    setBusy(false);
  };

  return <Panel title="Profile">
    <form onSubmit={save}>
      <Field label="Name" autoComplete="name" maxLength={100} value={name} onChange={e => setName(e.target.value)} />
      <Field label="Email address" value={user.email} readOnly />
      <Field label="User ID" hint="Share this with an organization admin so they can invite you." value={user.id} readOnly onFocus={e => e.target.select()} />
      <Notice value={notice} />
      <Button type="submit" busy={busy}>Save profile</Button>
    </form>
  </Panel>;
}

function Password() {
  const { user, explain } = useSession();
  const [notice, setNotice] = useState<NoticeValue>(null);
  const [busy, setBusy] = useState(false);

  const send = async () => {
    setBusy(true);
    try {
      await api.requestPasswordReset(user.email);
      setNotice({ tone: "success", text: `If email delivery is working, a reset link is on its way to ${user.email}.` });
    } catch (reason) {
      setNotice({ tone: "error", text: explain(reason) });
    }
    setBusy(false);
  };

  return <Panel title="Password" description="We'll email you a link to choose a new password. Using it signs you out everywhere.">
    <Notice value={notice} />
    <Button variant="secondary" busy={busy} onClick={() => void send()}>Email me a reset link</Button>
  </Panel>;
}

function DeleteAccount() {
  const { explain } = useSession();
  const router = useRouter();
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const remove = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api.deleteAccount(password);
      router.replace("/");
    } catch (reason) {
      setError(explain(reason));
      setBusy(false);
    }
  };

  return <Panel tone="danger" title="Delete account" description="This permanently removes your profile and ends every session. Transfer or delete any organizations you own first.">
    <form onSubmit={remove}>
      <Field label="Confirm with your password" type="password" autoComplete="current-password" required value={password} onChange={e => setPassword(e.target.value)} />
      <Notice value={error ? { tone: "error", text: error } : null} />
      <Button type="submit" variant="danger" busy={busy}>Delete my account</Button>
    </form>
  </Panel>;
}
