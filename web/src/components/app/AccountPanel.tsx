"use client";

import { useState } from "react";
import Link from "next/link";
import { useI18n } from "@/i18n/I18nProvider";
import { auth } from "@/lib/api";
import { useApi } from "@/lib/useApi";
import { useAppData } from "./AppData";

/** Who is signed in: the name on the leaderboard and signing out, or creating an account for a guest. */
export function AccountPanel() {
  const { locale, t } = useI18n();
  const a = t.auth;
  const api = useApi();
  const { me, reloadMe } = useAppData();
  const [name, setName] = useState<string | null>(null);
  const [status, setStatus] = useState<"idle" | "saving" | "saved" | "error">("idle");

  if (!me) return null;

  if (me.guest) {
    return (
      <section className="panel account-panel">
        <div className="panel-body account">
          <h2>{a.guestTitle}</h2>
          <p className="hint">{a.guestText}</p>
          <div>
            <Link className="btn" href={`/${locale}/login?next=${encodeURIComponent(`/${locale}/profile`)}`}>
              {a.createAccount}
            </Link>
          </div>
        </div>
      </section>
    );
  }

  const value = name ?? me.name ?? "";
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    setStatus("saving");
    try {
      await api.rename(value);
      setStatus("saved");
      setName(null);
      reloadMe();
    } catch {
      setStatus("error");
    }
  };
  const logout = async () => {
    await auth.logout().catch(() => {});
    // A full load drops everything the app kept about the signed-out user.
    // eslint-disable-next-line @next/next/no-location-assign-relative-destination
    window.location.assign(`/${locale}`);
  };

  return (
    <section className="panel account-panel">
      <div className="panel-body account">
        <div className="who">
          <h2>{a.accountTitle}</h2>
          <span>
            {a.signedInAs} {me.email}
          </span>
        </div>
        <form onSubmit={save}>
          <label>
            {a.name}
            <input
              value={value}
              maxLength={40}
              required
              autoComplete="nickname"
              onChange={(e) => {
                setName(e.target.value);
                setStatus("idle");
              }}
            />
          </label>
          <button type="submit" className="btn sm" disabled={status === "saving" || value.trim() === ""}>
            {a.save}
          </button>
          {me.mode !== "single" && (
            <button type="button" className="btn sm ghost" onClick={logout}>
              {a.logout}
            </button>
          )}
        </form>
        {status === "saved" && <p className="hint">{a.saved}</p>}
        {status === "error" && <p className="hint bad">{a.nameError}</p>}
      </div>
    </section>
  );
}
