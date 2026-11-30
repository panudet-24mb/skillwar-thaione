"use client";

import { useCallback, useEffect, useState } from "react";
import { errorMessage } from "./api";

/** Runs an async loader on mount and when `key` changes; errors become Thai messages. */
export function useAsync<T>(load: () => Promise<T>, key: string, enabled = true) {
  const [tick, setTick] = useState(0);
  const requestKey = `${key}#${tick}`;
  const [state, setState] = useState<{ doneKey: string | null; data: T | null; error: string | null }>({
    doneKey: null,
    data: null,
    error: null,
  });
  const reload = useCallback(() => setTick((t) => t + 1), []);

  useEffect(() => {
    if (!enabled) return;
    let cancelled = false;
    load().then(
      (data) => { if (!cancelled) setState({ doneKey: requestKey, data, error: null }); },
      (err: unknown) => { if (!cancelled) setState({ doneKey: requestKey, data: null, error: errorMessage(err) }); },
    );
    return () => { cancelled = true; };
    // `load` is recreated every render; `requestKey` decides when to reload
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [requestKey, enabled]);

  const loading = enabled && state.doneKey !== requestKey;
  return { data: state.data, error: loading ? null : state.error, loading, reload };
}
