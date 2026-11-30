import Link from "next/link";
import type { Locale } from "@/i18n/config";
import type { Dictionary } from "@/i18n/dictionaries";
import { Icon, type IconName } from "@/components/icons";
import { Heatmap } from "@/components/Heatmap";
import { LeaderboardTable } from "@/components/LeaderboardTable";
import { sampleHeat } from "@/lib/heat";
import { SiteNav } from "./SiteNav";
import { SiteFooter } from "./SiteFooter";
import { HeroTerminal } from "./HeroTerminal";
import { LabTerminal } from "./LabTerminal";
import { PricingPlans } from "./PricingPlans";

const STEP_STYLE: { icon: IconName; color: string }[] = [
  { icon: "compass", color: "var(--accent)" },
  { icon: "loop", color: "var(--pend)" },
  { icon: "flask", color: "var(--run)" },
];

const SAMPLE_BOARD = [
  { rank: 1, user: "marina.k", xp: 1180, delta: 2 },
  { rank: 2, user: "joao_ops", xp: 1090, delta: 0 },
  { rank: 3, user: "devrafa", xp: 960, delta: 1 },
  { rank: 4, user: "ana.sre", xp: 940, delta: 3 },
  { rank: 5, user: "k8s_luca", xp: 870, delta: -1 },
];

export function Faq({ t }: { t: Dictionary }) {
  return (
    <div className="faq">
      {t.faq.items.map((item, i) => (
        <details key={item.q} open={i === 0}>
          <summary>{item.q}</summary>
          <p>{item.a}</p>
        </details>
      ))}
    </div>
  );
}

export function Landing({ locale, t }: { locale: Locale; t: Dictionary }) {
  const learn = `/${locale}/learn`;
  return (
    <>
      <SiteNav locale={locale} t={t} />
      <main>
        <section className="hero">
          <div className="wrap">
            <div className="hero-copy">
              <span className="status-chip">
                <span className="dot live" style={{ "--c": "var(--run)" } as React.CSSProperties} />
                {t.hero.chip}
              </span>
              <h1>
                {t.hero.titleStart} <span className="hl">{t.hero.titleHighlight}</span>
              </h1>
              <p className="lede">{t.hero.lede}</p>
              <div className="hero-ctas">
                <Link className="btn lg" href={learn}>
                  <span>{t.hero.cta}</span>
                  <kbd>⏎</kbd>
                </Link>
                <Link className="btn ghost lg" href={`/${locale}/pricing`}>
                  {t.hero.plans}
                </Link>
              </div>
              <div className="hero-meta">
                <span>
                  <span className="dot" style={{ "--c": "var(--run)" } as React.CSSProperties} />
                  linux · docker · kubernetes
                </span>
                <span>
                  <span className="dot" style={{ "--c": "var(--accent)" } as React.CSSProperties} />
                  terraform · git · go
                </span>
              </div>
            </div>
            <HeroTerminal />
          </div>
        </section>

        <div className="metrics">
          <div className="wrap">
            <div className="metric">
              <b>~5 min</b>
              <span>{t.metrics.lesson}</span>
            </div>
            <div className="metric">
              <b>{t.metrics.realValue}</b>
              <span>{t.metrics.real}</span>
            </div>
            <div className="metric">
              <b>{t.careers.paths.length}</b>
              <span>{t.metrics.paths}</span>
            </div>
            <div className="metric">
              <b>en · pt-br</b>
              <span>{t.metrics.languages}</span>
            </div>
          </div>
        </div>

        <section className="section" id="how">
          <div className="wrap">
            <div className="sec-head">
              <span className="kicker">{t.how.kicker}</span>
              <h2>{t.how.title}</h2>
              <p>{t.how.lede}</p>
            </div>
            <div className="pipe">
              {t.how.steps.map((step, i) => (
                <div key={step.label} className="pstage" style={{ "--c": STEP_STYLE[i].color } as React.CSSProperties}>
                  <span className="node">
                    <Icon name={STEP_STYLE[i].icon} />
                  </span>
                  <span className="label">{step.label}</span>
                  <h3>{step.title}</h3>
                  <p>{step.text}</p>
                </div>
              ))}
            </div>
          </div>
        </section>

        <section className="section alt">
          <div className="wrap">
            <div className="sec-head">
              <span className="kicker">{t.formats.kicker}</span>
              <h2>{t.formats.title}</h2>
              <p>{t.formats.lede}</p>
            </div>
            <div className="formats">
              <article className="format">
                <div className="mini" aria-hidden="true">
                  <span className="dim">{t.formats.sampleComment}</span>
                  <div className="row">
                    <span className="k on">docker ps</span>
                    <span className="k">docker images</span>
                  </div>
                  <div className="row">
                    <span className="k">docker logs</span>
                  </div>
                </div>
                <h3>{t.formats.choose}</h3>
                <p>{t.formats.chooseText}</p>
              </article>
              <article className="format">
                <div className="mini" aria-hidden="true">
                  <span>
                    $ kubectl <span className="blank">scale</span> deploy web
                  </span>
                  <div className="row">
                    <span className="k">get</span>
                    <span className="k">apply</span>
                    <span className="k">delete</span>
                  </div>
                </div>
                <h3>{t.formats.complete}</h3>
                <p>{t.formats.completeText}</p>
              </article>
              <article className="format">
                <div className="mini" aria-hidden="true">
                  <span>$ git commit -m &quot;fix&quot; _</span>
                  <div className="row">
                    <span className="k">push</span>
                    <span className="k">-a</span>
                    <span className="k">--amend</span>
                  </div>
                </div>
                <h3>{t.formats.compose}</h3>
                <p>{t.formats.composeText}</p>
              </article>
              <article className="format">
                <div className="mini" aria-hidden="true">
                  <span className="ln">
                    <b>1</b>FROM node:22
                  </span>
                  <span className="ln">
                    <b>2</b>COPY . .
                  </span>
                  <span className="ln err">
                    <b>3</b>CMD [&quot;npm&quot; &quot;start&quot;]
                  </span>
                </div>
                <h3>{t.formats.debug}</h3>
                <p>{t.formats.debugText}</p>
              </article>
            </div>
          </div>
        </section>

        <section className="section labs" id="labs">
          <div className="wrap">
            <div>
              <div className="sec-head flush">
                <span className="kicker">{t.labs.kicker}</span>
                <h2>{t.labs.title}</h2>
                <p>{t.labs.lede}</p>
              </div>
              <ul className="checklist">
                {t.labs.points.map((p) => (
                  <li key={p}>
                    <Icon name="check" />
                    <span>{p}</span>
                  </li>
                ))}
              </ul>
            </div>
            <LabTerminal />
          </div>
        </section>

        <section className="section alt" id="paths">
          <div className="wrap">
            <div className="sec-head">
              <span className="kicker">{t.careers.kicker}</span>
              <h2>{t.careers.title}</h2>
              <p>{t.careers.lede}</p>
            </div>
            <div className="paths">
              {t.careers.paths.map((p) => (
                <article key={p.name} className={`path-card ${p.tracks.length ? "" : "soon"}`}>
                  <header>
                    <span className="dot" style={{ "--c": p.color } as React.CSSProperties} />
                    <h3>{p.name}</h3>
                  </header>
                  <p>{p.description}</p>
                  {p.tracks.length > 0 && (
                    <div className="graph">
                      {p.tracks.map((tr, i) => (
                        <span key={tr} style={{ display: "contents" }}>
                          {i > 0 && <i />}
                          <span>{tr}</span>
                        </span>
                      ))}
                    </div>
                  )}
                  <span className="eta">{p.eta}</span>
                </article>
              ))}
            </div>
          </div>
        </section>

        <section className="section habit">
          <div className="wrap">
            <div className="sec-head flush">
              <span className="kicker">{t.habit.kicker}</span>
              <h2>{t.habit.title}</h2>
              <p>{t.habit.lede}</p>
            </div>
            <div className="panels">
              <div className="panel">
                <div className="panel-head">
                  <h3 className="panel-title">
                    <span className="dot" style={{ "--c": "var(--run)" } as React.CSSProperties} />
                    {t.habit.uptime}
                  </h3>
                  <span className="mono">{t.habit.last14}</span>
                </div>
                <div className="panel-body">
                  <div className="big-stat">
                    <b>12d</b>
                    <span>{t.habit.uptimeSub}</span>
                  </div>
                  <Heatmap levels={sampleHeat()} label={t.habit.uptime} />
                  <div className="heat-legend">
                    <span>{t.habit.less}</span>
                    <span>
                      <span className="dot" style={{ "--c": "var(--fail)" } as React.CSSProperties} />
                      {t.habit.incident}
                    </span>
                    <span>{t.habit.more}</span>
                  </div>
                </div>
              </div>
              <div className="panel">
                <div className="panel-head">
                  <h3 className="panel-title">
                    <span className="dot" style={{ "--c": "var(--accent)" } as React.CSSProperties} />
                    {t.habit.board}
                  </h3>
                  <span className="mono">
                    {t.habit.resets} · {t.habit.sample}
                  </span>
                </div>
                <div className="panel-body">
                  <LeaderboardTable rows={SAMPLE_BOARD} t={t} />
                </div>
              </div>
            </div>
          </div>
        </section>

        <section className="section alt" id="pricing">
          <div className="wrap">
            <div className="sec-head center">
              <span className="kicker">{t.pricing.kicker}</span>
              <h2>{t.pricing.title}</h2>
            </div>
            <PricingPlans />
          </div>
        </section>

        <section className="section">
          <div className="wrap">
            <div className="sec-head center">
              <span className="kicker">faq</span>
              <h2>{t.faq.title}</h2>
            </div>
            <Faq t={t} />
          </div>
        </section>

        <section className="cta-band">
          <div className="wrap">
            <div>
              <p className="prompt">$ certdaily start --today</p>
              <h2>{t.cta.title}</h2>
            </div>
            <Link className="btn lg" href={learn}>
              <span>{t.cta.button}</span>
              <kbd>⏎</kbd>
            </Link>
          </div>
        </section>
      </main>
      <SiteFooter locale={locale} t={t} />
    </>
  );
}
