"use client";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { api } from "../../lib/api";
import type { Session } from "../../types";
import { ConfirmButton, Notice, PageTitle, Panel } from "../ui/controls";
import type { NoticeValue } from "../ui/controls";
import { useSession } from "./SessionProvider";
import { useResource } from "./useResource";

const format = (value: string) => new Date(value).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" });

export function Sessions() {
  const { explain } = useSession();
  const router = useRouter();
  const { data, error, refresh } = useResource(api.sessions);
  const [notice, setNotice] = useState<NoticeValue>(null);

  const revoke = async (session: Session) => {
    try {
      await api.revokeSession(session.id);
      if (session.current) { router.replace("/sign-in"); return; }
      setNotice({ tone: "success", text: "Session ended." });
      await refresh();
    } catch (reason) {
      setNotice({ tone: "error", text: explain(reason) });
    }
  };

  return <>
    <PageTitle title="Sessions">End any session you don&apos;t recognize.</PageTitle>
    <Notice value={notice ?? (error ? { tone: "error", text: error } : null)} />
    <Panel title="Signed-in sessions">
      {!data ? !error && <p>Loading sessions…</p> : <div className="ui-scroll"><table>
        <thead><tr><th>Signed in</th><th>Expires</th><th>Status</th><th><span className="ui-hidden">Actions</span></th></tr></thead>
        <tbody>{data.map(session => <tr key={session.id}>
          <td>{format(session.created_at)}</td><td>{format(session.expires_at)}</td>
          <td><span className={`ui-tag ${session.revoked ? "" : "good"}`}>{session.current ? "This device" : session.revoked ? "Ended" : "Active"}</span></td>
          <td className="ui-actions">{!session.revoked && <ConfirmButton label="End session" confirmLabel={session.current ? "Sign me out" : "End it"} onConfirm={() => revoke(session)} />}</td>
        </tr>)}</tbody>
      </table></div>}
    </Panel>
  </>;
}
