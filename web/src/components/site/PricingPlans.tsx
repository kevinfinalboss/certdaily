"use client";

import { useState } from "react";
import Link from "next/link";
import { useI18n } from "@/i18n/I18nProvider";
import { Icon } from "@/components/icons";

function Features({ items, missing = [] }: { items: string[]; missing?: string[] }) {
  return (
    <ul>
      {items.map((f) => (
        <li key={f}>
          <Icon name="check" />
          <span>{f}</span>
        </li>
      ))}
      {missing.map((f) => (
        <li key={f} className="no">
          <Icon name="check" />
          <span>{f}</span>
        </li>
      ))}
    </ul>
  );
}

export function PricingPlans() {
  const { locale, t } = useI18n();
  const p = t.pricing;
  const [yearly, setYearly] = useState(true);
  const learn = `/${locale}/learn`;

  return (
    <>
      <div className="billing">
        <div className="seg" role="group" aria-label="Billing period">
          <button type="button" aria-pressed={!yearly} onClick={() => setYearly(false)}>
            {p.monthly}
          </button>
          <button type="button" aria-pressed={yearly} onClick={() => setYearly(true)}>
            {p.yearly} <span className="save">-30%</span>
          </button>
        </div>
      </div>
      <div className="plans">
        <article className="plan">
          <div>
            <h3>Free</h3>
            <p className="for">{p.free.for}</p>
          </div>
          <div className="price">
            <b>R$ 0</b>
          </div>
          <p className="price-note">{p.free.note}</p>
          <Features items={p.free.features} missing={p.free.missing} />
          <Link className="btn ghost" href={learn}>
            {p.free.cta}
          </Link>
        </article>
        <article className="plan pro">
          <span className="flag">{p.popular}</span>
          <div>
            <h3>Pro</h3>
            <p className="for">{p.pro.for}</p>
          </div>
          <div className="price">
            <b>{yearly ? "R$ 20" : "R$ 29"}</b>
            <span>{p.perMonth}</span>
          </div>
          <p className="price-note">{yearly ? p.yearNote : p.monthNote}</p>
          <Features items={p.pro.features} />
          <Link className="btn" href={learn}>
            <span>{p.pro.cta}</span>
            <kbd>⏎</kbd>
          </Link>
        </article>
        <article className="plan">
          <div>
            <h3>Teams</h3>
            <p className="for">{p.teams.for}</p>
          </div>
          <div className="price">
            <b>{yearly ? "R$ 35" : "R$ 49"}</b>
            <span>{p.perSeat}</span>
          </div>
          <p className="price-note">{p.teams.note}</p>
          <Features items={p.teams.features} />
          <Link className="btn ghost" href={`/${locale}/pricing`}>
            {p.teams.cta}
          </Link>
        </article>
      </div>
      <p className="example-note">{p.example}</p>
    </>
  );
}
