"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { apiFor } from "@/lib/api";
import { localeTags } from "@/i18n/config";
import { useI18n } from "@/i18n/I18nProvider";

export function useApi() {
  const { locale } = useI18n();
  return useMemo(() => apiFor(localeTags[locale]), [locale]);
}

type Load<T> = { data: T | null; error: boolean; reload: () => void };

/** Runs an API call on mount and again whenever key changes. */
export function useLoad<T>(fn: () => Promise<T>, key: unknown): Load<T> {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState(false);
  const [nonce, setNonce] = useState(0);
  const fnRef = useRef(fn);

  useEffect(() => {
    fnRef.current = fn;
  });

  useEffect(() => {
    let alive = true;
    fnRef
      .current()
      .then((d) => {
        if (!alive) return;
        setData(d);
        setError(false);
      })
      .catch(() => {
        if (alive) setError(true);
      });
    return () => {
      alive = false;
    };
  }, [key, nonce]);

  return { data, error, reload: () => setNonce((n) => n + 1) };
}
