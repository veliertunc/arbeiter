"use client";
import { usePathname, useRouter } from "next/navigation";
import { createContext, useCallback, useContext, useEffect, useState } from "react";
import type { ReactNode } from "react";
import { api } from "../../lib/api";
import { errorMessage, isSessionExpired } from "../../lib/errors";
import type { User } from "../../types";
import { Button } from "../ui/controls";

type SessionContext = {
  user: User;
  setUser: (user: User) => void;
  /** Returns a message to display, or sends the user to sign-in when the session has ended. */
  explain: (error: unknown) => string;
};

const Context = createContext<SessionContext | null>(null);

export function useSession() {
  const value = useContext(Context);
  if (!value) throw new Error("useSession must be used inside SessionProvider");
  return value;
}

export function SessionProvider({ children }: { children: ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const [user, setUser] = useState<User | null>(null);
  const [error, setError] = useState("");

  const explain = useCallback((reason: unknown) => {
    if (isSessionExpired(reason)) router.replace(`/sign-in?next=${encodeURIComponent(pathname)}`);
    return errorMessage(reason);
  }, [router, pathname]);

  const load = useCallback(() => {
    setError("");
    api.me().then(setUser).catch(reason => {
      if (isSessionExpired(reason)) explain(reason);
      else setError(errorMessage(reason));
    });
  }, [explain]);

  useEffect(() => { if (!user) load(); }, [user, load]);

  if (error) return <main className="ui ui-center"><p role="alert">{error}</p><Button onClick={load}>Try again</Button></main>;
  if (!user) return <main className="ui ui-center"><p>Loading your account…</p></main>;
  return <Context value={{ user, setUser, explain }}>{children}</Context>;
}
