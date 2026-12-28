import Link from "next/link";
import type { ReactNode } from "react";

export function AuthShell({ title, description, children, footer }: { title: string; description: string; children: ReactNode; footer?: ReactNode }) {
  return <main className="ui auth-shell">
    <Link className="brand" href="/"><span>a</span> arbeiter</Link>
    <div className="auth-box">
      <h1>{title}</h1>
      <p className="auth-lead">{description}</p>
      {children}
    </div>
    {footer && <p className="auth-foot">{footer}</p>}
  </main>;
}
