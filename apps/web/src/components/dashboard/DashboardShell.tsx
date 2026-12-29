"use client";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useState } from "react";
import type { ReactNode } from "react";
import { api } from "../../lib/api";
import { accountLabel } from "../../lib/validation";
import { isSessionExpired } from "../../lib/errors";
import { Button, Notice } from "../ui/controls";
import { useSession } from "./SessionProvider";

const links = [
  { href: "/dashboard", label: "Overview" },
  { href: "/dashboard/organizations", label: "Organizations" },
  { href: "/dashboard/sessions", label: "Sessions" },
  { href: "/dashboard/account", label: "Account" },
];

export function DashboardShell({ children }: { children: ReactNode }) {
  const { user, explain } = useSession();
  const pathname = usePathname();
  const router = useRouter();
  const [error, setError] = useState("");

  const signOut = async () => {
    try {
      await api.signOut();
    } catch (reason) {
      // Stay put on failure: leaving would suggest the session had ended.
      if (!isSessionExpired(reason)) { setError(explain(reason)); return; }
    }
    router.replace("/sign-in");
  };

  return <div className="ui dash">
    <aside className="dash-side">
      <Link className="brand" href="/"><span>a</span> arbeiter</Link>
      <nav aria-label="Dashboard">{links.map(({ href, label }) => {
        const active = href === "/dashboard" ? pathname === href : pathname.startsWith(href);
        return <Link key={href} href={href} aria-current={active ? "page" : undefined}>{label}</Link>;
      })}</nav>
      <div className="dash-user">
        <b>{user.name || "No name set"}</b><small>{accountLabel(user)}</small>
        <Notice value={error ? { tone: "error", text: error } : null} />
        <Button variant="secondary" onClick={() => void signOut()}>Sign out</Button>
      </div>
    </aside>
    <main className="dash-main">{children}</main>
  </div>;
}
