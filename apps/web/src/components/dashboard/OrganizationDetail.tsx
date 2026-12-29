"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../lib/api";
import { UUID_PATTERN } from "../../lib/validation";
import type { Member, Organization, PendingInvitation } from "../../types";
import { Button, ConfirmButton, Field, Notice, PageTitle, Panel } from "../ui/controls";
import type { NoticeValue } from "../ui/controls";
import { useSession } from "./SessionProvider";
import { useResource } from "./useResource";

type AssignableRole = "admin" | "member";

export function OrganizationDetail({ id }: { id: string }) {
  const { user, explain } = useSession();
  const router = useRouter();
  const [invitesVersion, setInvitesVersion] = useState(0);
  const { data: organizations, error, refresh: refreshOrganization } = useResource(api.organizations);
  const loadMembers = useCallback(() => api.members(id), [id]);
  const members = useResource(loadMembers);
  const [notice, setNotice] = useState<NoticeValue>(null);
  const org = organizations?.find(item => item.id === id);

  if (error) return <Notice value={{ tone: "error", text: error }} />;
  if (!organizations) return <p>Loading organization…</p>;
  if (!org) return <><PageTitle title="Organization not found">It was deleted, or you&apos;re not a member.</PageTitle><Link href="/dashboard/organizations">Back to organizations</Link></>;

  const isOwner = org.role === "owner";
  const canManage = isOwner || org.role === "admin";

  const run = async (action: () => Promise<unknown>, success: string) => {
    try {
      await action();
      setNotice({ tone: "success", text: success });
      await members.refresh();
    } catch (reason) {
      setNotice({ tone: "error", text: explain(reason) });
    }
  };

  const leave = async () => {
    try {
      await api.removeMember(id, user.id);
      router.replace("/dashboard/organizations");
    } catch (reason) {
      setNotice({ tone: "error", text: explain(reason) });
    }
  };

  // Admins manage members; only the owner manages admins. The owner's own membership is fixed.
  const canEdit = (member: Member) => member.role !== "owner" && member.id !== user.id && (isOwner || (canManage && member.role === "member"));

  return <>
    <Link className="ui-back" href="/dashboard/organizations">← Organizations</Link>
    <PageTitle title={org.name}>{org.slug} · You&apos;re {org.role === "member" ? "a member" : org.role === "admin" ? "an admin" : "the owner"}.</PageTitle>
    <Notice value={notice} />
    <Panel title="Members">
      <Notice value={members.error ? { tone: "error", text: members.error } : null} />
      {!members.data ? !members.error && <p>Loading members…</p> : <div className="ui-scroll"><table>
        <thead><tr><th>Member</th><th>Email status</th><th>Role</th><th><span className="ui-hidden">Actions</span></th></tr></thead>
        <tbody>{members.data.map(member => <tr key={member.id}>
          <td><b>{member.name || member.email}</b>{member.name && <small>{member.email}</small>}</td>
          <td><span className={`ui-tag ${member.email_verified ? "good" : ""}`}>{member.email_verified ? "Verified" : "Unverified"}</span></td>
          <td>{isOwner && canEdit(member) ?
            <select aria-label={`Role for ${member.email}`} value={member.role} onChange={e => void run(() => api.setMember(id, member.id, e.target.value as AssignableRole), `${member.email} is now ${e.target.value === "admin" ? "an admin" : "a member"}.`)}>
              <option value="member">member</option><option value="admin">admin</option>
            </select> : <span className="ui-tag">{member.role}</span>}</td>
          <td className="ui-actions">{canEdit(member) && <ConfirmButton label="Remove" confirmLabel="Remove member" onConfirm={() => run(() => api.removeMember(id, member.id), `${member.email} was removed.`)} />}</td>
        </tr>)}</tbody>
      </table></div>}
    </Panel>
    {canManage && <InviteMember isOwner={isOwner} members={members.data ?? []} onAdd={async (userID, role) => {
      await api.setMember(id, userID, role);
      setNotice({ tone: "success", text: "Invitation created. They'll find it on their Organizations page." });
      setInvitesVersion(version => version + 1);
    }} />}
    {canManage && user.email_verified && <PendingInvitations key={invitesVersion} org={id} isOwner={isOwner} />}
    {!isOwner && <Panel title="Leave organization" description="You'll need a new invitation to come back.">
      <ConfirmButton label="Leave" confirmLabel="Leave organization" onConfirm={leave} />
    </Panel>}
    {isOwner && <TransferOwnership org={org} members={(members.data ?? []).filter(member => member.id !== user.id)} onTransferred={async name => {
      setNotice({ tone: "success", text: `${name} is now the owner. You're an admin.` });
      await Promise.all([refreshOrganization(), members.refresh()]);
    }} />}
    {isOwner && <DeleteOrganization org={org} />}
  </>;
}

function InviteMember({ isOwner, members, onAdd }: { isOwner: boolean; members: Member[]; onAdd: (userID: string, role: AssignableRole) => Promise<void> }) {
  const { explain } = useSession();
  const [userID, setUserID] = useState("");
  const [role, setRole] = useState<AssignableRole>("member");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const add = async (event: FormEvent) => {
    event.preventDefault();
    const id = userID.trim().toLowerCase();
    // The API would treat this as a role change for an existing member.
    if (members.some(member => member.id === id)) { setError("That person is already in this organization."); return; }
    setError("");
    setBusy(true);
    try {
      await onAdd(id, role);
      setUserID("");
    } catch (reason) {
      setError(explain(reason));
    }
    setBusy(false);
  };

  return <Panel title="Invite a member" description="Ask them for the user ID on their Account page. They join once they accept.">
    <form onSubmit={add}>
      <Field label="User ID" required pattern={`\\s*${UUID_PATTERN}\\s*`} title="A user ID, such as 123e4567-e89b-42d3-a456-426614174000" value={userID} onChange={e => setUserID(e.target.value)} />
      {isOwner && <label className="ui-field">Role<select value={role} onChange={e => setRole(e.target.value as AssignableRole)}><option value="member">member</option><option value="admin">admin</option></select></label>}
      <Notice value={error ? { tone: "error", text: error } : null} />
      <Button type="submit" busy={busy}>Invite</Button>
    </form>
  </Panel>;
}

function PendingInvitations({ org, isOwner }: { org: string; isOwner: boolean }) {
  const { explain } = useSession();
  const load = useCallback(() => api.pendingInvitations(org), [org]);
  const { data, error, refresh } = useResource<PendingInvitation[]>(load);
  const [failure, setFailure] = useState("");
  const problem = failure || error;
  if (!data?.length && !problem) return null;

  const cancel = async (userID: string) => {
    try {
      await api.cancelInvitation(org, userID);
      setFailure("");
      await refresh();
    } catch (reason) {
      setFailure(explain(reason));
    }
  };

  return <Panel title="Pending invitations">
    <Notice value={problem ? { tone: "error", text: problem } : null} />
    {!!data?.length && <div className="ui-scroll"><table>
      <thead><tr><th>User ID</th><th>Role</th><th>Expires</th><th><span className="ui-hidden">Actions</span></th></tr></thead>
      <tbody>{data.map(item => <tr key={item.user_id}>
        <td>{item.user_id}</td><td><span className="ui-tag">{item.role}</span></td>
        <td>{new Date(item.expires_at).toLocaleDateString(undefined, { dateStyle: "medium" })}</td>
        <td className="ui-actions">{(isOwner || item.role === "member") && <ConfirmButton label="Cancel" confirmLabel="Cancel invitation" onConfirm={() => cancel(item.user_id)} />}</td>
      </tr>)}</tbody>
    </table></div>}
  </Panel>;
}

function TransferOwnership({ org, members, onTransferred }: { org: Organization; members: Member[]; onTransferred: (name: string) => Promise<void> }) {
  const { user, explain } = useSession();
  const eligible = members.filter(member => member.email_verified);
  const [target, setTarget] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const transfer = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api.transferOrganization(org.id, target, password);
      await onTransferred(eligible.find(member => member.id === target)?.email ?? "The new owner");
    } catch (reason) {
      setError(explain(reason));
      setBusy(false);
    }
  };

  return <Panel tone="danger" title="Transfer ownership" description="The new owner takes full control. You become an admin.">
    {eligible.length === 0 ? <p>Invite someone first. The new owner must be a member with a verified email.</p> : <form onSubmit={transfer}>
      <label className="ui-field">New owner<select required value={target} onChange={e => setTarget(e.target.value)}>
        <option value="">Choose a member</option>
        {eligible.map(member => <option key={member.id} value={member.id}>{member.name ? `${member.name} (${member.email})` : member.email}</option>)}
      </select></label>
      {user.has_password && <Field label="Confirm with your password" type="password" autoComplete="current-password" required value={password} onChange={e => setPassword(e.target.value)} />}
      <Notice value={error ? { tone: "error", text: error } : null} />
      <Button type="submit" variant="danger" busy={busy}>Transfer ownership</Button>
    </form>}
  </Panel>;
}

function DeleteOrganization({ org }: { org: Organization }) {
  const { explain } = useSession();
  const router = useRouter();
  const [typed, setTyped] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const remove = async (event: FormEvent) => {
    event.preventDefault();
    setBusy(true);
    try {
      await api.deleteOrganization(org.id);
      router.replace("/dashboard/organizations");
    } catch (reason) {
      setError(explain(reason));
      setBusy(false);
    }
  };

  return <Panel tone="danger" title="Delete organization" description="Every member loses access. This can't be undone here.">
    <form onSubmit={remove}>
      <Field label={`Type ${org.slug} to confirm`} required autoComplete="off" value={typed} onChange={e => setTyped(e.target.value)} />
      <Notice value={error ? { tone: "error", text: error } : null} />
      <Button type="submit" variant="danger" busy={busy} disabled={typed !== org.slug}>Delete organization</Button>
    </form>
  </Panel>;
}
