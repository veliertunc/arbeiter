"use client";
import { useCallback, useEffect, useState } from "react";
import { useSession } from "./SessionProvider";

/** Loads data on mount and on demand. Pass a stable `load` function. */
export function useResource<T>(load: () => Promise<T>) {
  const { explain } = useSession();
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState("");

  const refresh = useCallback(async () => {
    try {
      setData(await load());
      setError("");
    } catch (reason) {
      setError(explain(reason));
    }
  }, [load, explain]);

  useEffect(() => { void refresh(); }, [refresh]);
  return { data, error, refresh };
}
