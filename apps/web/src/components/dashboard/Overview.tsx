"use client";
import Link from "next/link";
import { api } from "../../lib/api";
import { accountLabel } from "../../lib/validation";
import { PageTitle } from "../ui/controls";
import { useSession } from "./SessionProvider";
import { useResource } from "./useResource";
import { VerificationNotice } from "./VerificationNotice";

export function Overview() {
  const { user } = useSession();
  const organizations = useResource(api.organizations);
  const invitations = useResource(api.invitations);
  const waiting = invitations.data?.length ?? 0;
  const sessions = useResource(api.sessions);
  const active = sessions.data?.filter(session => !session.revoked).length;

  return <>
    <PageTitle title={user.name ? `Hello, ${user.name}` : "Overview"}>Your account at a glance.</PageTitle>
    <VerificationNotice />
    <div className="ui-tiles">
      <Link href="/dashboard/organizations"><span>Organizations</span><strong>{organizations.data?.length ?? "–"}</strong><small>{organizations.error || (waiting ? `${waiting} invitation${waiting === 1 ? "" : "s"} waiting` : "Teams you belong to")}</small></Link>
      <Link href="/dashboard/sessions"><span>Active sessions</span><strong>{active ?? "–"}</strong><small>{sessions.error || "Devices signed in now"}</small></Link>
      <Link href="/dashboard/account"><span>Email</span><strong>{user.email_verified ? "Verified" : user.email ? "Unverified" : "Not added"}</strong><small>{accountLabel(user)}</small></Link>
    </div>
  </>;
}
