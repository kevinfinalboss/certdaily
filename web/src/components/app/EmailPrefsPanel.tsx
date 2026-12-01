"use client";

import { useState } from "react";
import { useI18n } from "@/i18n/I18nProvider";
import type { EmailPrefs } from "@/lib/api";
import { useApi, useLoad } from "@/lib/useApi";
import { useAppData } from "./AppData";

const KEYS = ["streakRisk", "streakLost", "weekly", "reviewDue"] as const;

/** Switches for the optional emails. Each change saves at once. */
export function EmailPrefsPanel() {
  const { t } = useI18n();
  const e = t.emails;
  const api = useApi();
  const { me } = useAppData();
  const loaded = useLoad(() => (me && !me.guest ? api.emailPrefs() : Promise.resolve(null)), `${api ? "api" : ""}-${me?.guest}`);
  const [prefs, setPrefs] = useState<EmailPrefs | null>(null);
  const [error, setError] = useState(false);
  const current = prefs ?? loaded.data;

  if (!me || me.guest || !current) return null;

  const toggle = async (key: (typeof KEYS)[number]) => {
    const next = { ...current, [key]: !current[key] };
    setPrefs(next);
    setError(false);
    try {
      setPrefs(await api.setEmailPrefs(next));
    } catch {
      setPrefs(current);
      setError(true);
    }
  };

  return (
    <section className="panel account-panel" id="emails">
      <div className="panel-body account">
        <div className="who">
          <h2>{e.title}</h2>
        </div>
        <p className="hint">{e.lede}</p>
        <ul className="switches">
          {KEYS.map((key) => (
            <li key={key}>
              <label>
                <span>
                  <b>{e[key]}</b>
                  <small>{e[`${key}Text`]}</small>
                </span>
                <input type="checkbox" role="switch" checked={current[key]} onChange={() => toggle(key)} />
              </label>
            </li>
          ))}
        </ul>
        {error && <p className="hint bad">{e.saveError}</p>}
      </div>
    </section>
  );
}
