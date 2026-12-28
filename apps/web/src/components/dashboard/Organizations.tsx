"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../lib/api";
import { SLUG_PATTERN, slugify } from "../../lib/validation";
import { Button, ConfirmButton, Field, Notice, PageTitle, Panel } from "../ui/controls";
import type { NoticeValue } from "../ui/controls";
import { useSession } from "./SessionProvider";
import { useResource } from "./useResource";
import { VerificationNotice } from "./VerificationNotice";

export function Organizations() {
  const { user } = useSession();
  const { data, error, refresh } = useResource(api.organizations);
  return <>
    <PageTitle title="Organizations">Teams you own or belong to.</PageTitle>
    <VerificationNotice />
    <Invitations onAccepted={refresh} />
    <Panel title="Your organizations">
      <Notice value={error ? { tone: "error", text: error } : null} />
      {!data ? !error && <p>Loading organizations…</p> : data.length === 0 ? <p>You don&apos;t belong to an organization yet. Create one, or send your user ID to an admin so they can invite you.</p> :
        <ul className="ui-list">{data.map(org => <li key={org.id}><Link href={`/dashboard/organizations/${org.id}`}>
          <span><b>{org.name}</b><small>{org.slug}</small></span><span className="ui-tag">{org.role}</span>
        </Link></li>)}</ul>}
    </Panel>
    {user.email_verified && <CreateOrganization />}
  </>;
}

function Invitations({ onAccepted }: { onAccepted: () => Promise<void> }) {
  const { user, explain } = useSession();
  const { data, error, refresh } = useResource(api.invitations);
  const [notice, setNotice] = useState<NoticeValue>(null);
  const [busy, setBusy] = useState("");
  if (!data?.length && !notice && !error) return null;

  const answer = async (id: string, action: () => Promise<unknown>, success: string) => {
    setBusy(id);
    try {
      await action();
      setNotice({ tone: "success", text: success });
      await Promise.all([refresh(), onAccepted()]);
    } catch (reason) {
      setNotice({ tone: "error", text: explain(reason) });
    }
    setBusy("");
  };

  return <Panel title="Invitations">
    <Notice value={notice ?? (error ? { tone: "error", text: error } : null)} />
    {!!data?.length && <div className="ui-scroll"><table>
      <thead><tr><th>Organization</th><th>Role</th><th>Expires</th><th><span className="ui-hidden">Actions</span></th></tr></thead>
      <tbody>{data.map(item => <tr key={item.organization_id}>
        <td><b>{item.name}</b><small>{item.slug}</small></td>
        <td><span className="ui-tag">{item.role}</span></td>
        <td>{new Date(item.expires_at).toLocaleDateString(undefined, { dateStyle: "medium" })}</td>
        <td className="ui-actions"><span className="ui-confirm">
          <Button disabled={!user.email_verified} busy={busy === item.organization_id} onClick={() => void answer(item.organization_id, () => api.acceptInvitation(item.organization_id), `You joined ${item.name}.`)}>Accept</Button>
          <ConfirmButton label="Decline" confirmLabel="Decline invitation" onConfirm={() => answer(item.organization_id, () => api.declineInvitation(item.organization_id), `You declined ${item.name}.`)} />
        </span></td>
      </tr>)}</tbody>
    </table></div>}
  </Panel>;
}

function CreateOrganization() {
  const { explain } = useSession();
  const router = useRouter();
  const [name, setName] = useState("");
  const [customSlug, setCustomSlug] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const slug = customSlug ?? slugify(name);

  const create = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      const org = await api.createOrganization(name, slug);
      router.push(`/dashboard/organizations/${org.id}`);
    } catch (reason) {
      setError(explain(reason));
      setBusy(false);
    }
  };

  return <Panel title="Create an organization" description="You'll be its owner.">
    <form onSubmit={create}>
      <Field label="Name" required maxLength={120} value={name} onChange={e => setName(e.target.value)} />
      <Field label="Slug" hint="3 to 63 lowercase letters, numbers and single hyphens. It must be unique." required minLength={3} maxLength={63} pattern={SLUG_PATTERN} value={slug} onChange={e => setCustomSlug(e.target.value)} />
      <Notice value={error ? { tone: "error", text: error } : null} />
      <Button type="submit" busy={busy}>Create organization</Button>
    </form>
  </Panel>;
}
