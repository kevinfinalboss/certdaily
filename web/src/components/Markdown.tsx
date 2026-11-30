"use client";

import Link from "next/link";
import ReactMarkdown, { defaultUrlTransform } from "react-markdown";
import remarkGfm from "remark-gfm";
import { useI18n } from "@/i18n/I18nProvider";

const MAN = "man:";

/**
 * Renders concept text written in Markdown. Links written as `man:<concept>`
 * point to another page of the manual; other links open in a new tab.
 */
export function Markdown({ text }: { text: string }) {
  const { locale } = useI18n();
  return (
    <div className="md">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        urlTransform={(url) => (url.startsWith(MAN) ? url : defaultUrlTransform(url))}
        components={{
          a: ({ href = "", children }) =>
            href.startsWith(MAN) ? (
              <Link href={`/${locale}/man/${encodeURIComponent(href.slice(MAN.length))}`}>{children}</Link>
            ) : (
              <a href={href} target="_blank" rel="noreferrer">
                {children}
              </a>
            ),
          pre: ({ children }) => (
            <div className="md-term">
              <div className="term-head">
                <i />
                <i />
                <i />
              </div>
              <pre>{children}</pre>
            </div>
          ),
          table: ({ children }) => (
            <div className="md-table">
              <table>{children}</table>
            </div>
          ),
        }}
      >
        {text}
      </ReactMarkdown>
    </div>
  );
}
