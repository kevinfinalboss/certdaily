import Link from "next/link";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import type { Locale } from "@/i18n/config";
import type { Dictionary } from "@/i18n/dictionaries";
import { legal } from "@/legal/meta";

/** An anchor id for a heading: lowercase, without accents, words joined by dashes. */
function slug(text: string) {
  return text
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
}

function text(children: React.ReactNode): string {
  if (typeof children === "string" || typeof children === "number") return String(children);
  if (Array.isArray(children)) return children.map(text).join("");
  if (children && typeof children === "object" && "props" in children) {
    return text((children as React.ReactElement<{ children?: React.ReactNode }>).props.children);
  }
  return "";
}

/** A legal document in Markdown, with a table of contents built from its sections. */
export function LegalDoc({ locale, t, kicker, title, body }: { locale: Locale; t: Dictionary; kicker: string; title: string; body: string }) {
  const sections = [...body.matchAll(/^## (.+)$/gm)].map((m) => m[1]);
  const effective = new Date(`${legal.effective}T12:00:00Z`).toLocaleDateString(locale === "pt-br" ? "pt-BR" : "en", {
    day: "numeric",
    month: "long",
    year: "numeric",
  });
  return (
    <>
      <div className="page-head">
        <div className="wrap">
          <span className="kicker">{kicker}</span>
          <h1>{title}</h1>
          <p>{t.legal.effective(effective)}</p>
          {locale !== "pt-br" && <p className="legal-note">{t.legal.translationNote}</p>}
        </div>
      </div>
      <div className="wrap legal">
        <nav className="legal-toc" aria-label={t.legal.contents}>
          <span className="mono">{t.legal.contents}</span>
          <ol>
            {sections.map((s) => (
              <li key={s}>
                <a href={`#${slug(s)}`}>{s.replace(/^\d+\.\s*/, "")}</a>
              </li>
            ))}
          </ol>
        </nav>
        <article className="legal-body">
          <ReactMarkdown
            remarkPlugins={[remarkGfm]}
            components={{
              h2: ({ children }) => <h2 id={slug(text(children))}>{children}</h2>,
              h3: ({ children }) => <h3 id={slug(text(children))}>{children}</h3>,
              a: ({ href = "", children }) =>
                href.startsWith("/") ? <Link href={href}>{children}</Link> : <a href={href}>{children}</a>,
              table: ({ children }) => (
                <div className="table-scroll">
                  <table>{children}</table>
                </div>
              ),
            }}
          >
            {body}
          </ReactMarkdown>
        </article>
      </div>
    </>
  );
}
