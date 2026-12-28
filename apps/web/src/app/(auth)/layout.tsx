import type { Metadata } from "next";
import type { ReactNode } from "react";
import "../ui.css";

// Reset and verification URLs carry tokens, so never send them as a referrer.
export const metadata: Metadata = { title: "Arbeiter — Account access", referrer: "no-referrer" };
export default function AuthLayout({ children }: { children: ReactNode }) { return children; }
