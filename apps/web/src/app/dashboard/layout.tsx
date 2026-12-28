import type { Metadata } from "next";
import type { ReactNode } from "react";
import { DashboardShell } from "../../components/dashboard/DashboardShell";
import { SessionProvider } from "../../components/dashboard/SessionProvider";
import "../ui.css";

export const metadata: Metadata = { title: "Arbeiter — Dashboard" };
export default function DashboardLayout({ children }: { children: ReactNode }) {
  return <SessionProvider><DashboardShell>{children}</DashboardShell></SessionProvider>;
}
