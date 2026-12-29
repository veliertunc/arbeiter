"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { errorMessage } from "../../lib/errors";
import { finishProvider } from "../../lib/oauth";
import { Notice } from "../ui/controls";
import { AuthShell } from "./AuthShell";

const EXPIRED = "This sign-in expired or was started in another tab. Start again.";
const REASONS: Record<string, string> = {
  access_denied: "You cancelled the sign-in.",
  provider_error: "The provider couldn't confirm your account. Try again, or use another way to sign in.",
};

export function OAuthCallback({ code, error }: { code: string; error: string }) {
  const router = useRouter();
  const [problem, setProblem] = useState(code ? "" : REASONS[error] ?? EXPIRED);
  const started = useRef(false);

  useEffect(() => {
    // The code works once, and React runs effects twice in development.
    if (!code || started.current) return;
    started.current = true;
    finishProvider(code)
      .then(next => next ? router.replace(next) : setProblem(EXPIRED))
      .catch(reason => setProblem(errorMessage(reason)));
  }, [code, router]);

  if (!problem) return <AuthShell title="Signing you in" description="This only takes a moment."><span /></AuthShell>;
  return <AuthShell title="Sign-in didn't finish" description="You haven't been signed in.">
    <Notice value={{ tone: "error", text: problem }} />
    <Link className="ui-button primary" href="/sign-in">Back to sign in</Link>
  </AuthShell>;
}
