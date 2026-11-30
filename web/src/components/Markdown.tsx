"use client";

import Link from "next/link";
import ReactMarkdown, { defaultUrlTransform } from "react-markdown";
import remarkGfm from "remark-gfm";
import { useSyncExternalStore } from "react";
import { useI18n } from "@/i18n/I18nProvider";
import { Diagram } from "@/components/diagram/Diagram";

const MAN = "man:";
const MEDIA = "media:";
const VIDEO = /\.(mp4|webm)$/i;

const REDUCED = "(prefers-reduced-motion: reduce)";
function subscribeMotion(onChange: () => void) {
  const mq = window.matchMedia(REDUCED);
  mq.addEventListener("change", onChange);
  return () => mq.removeEventListener("change", onChange);
}

/** A file from content/media, served by the API. Videos loop silently like a GIF. */
function Media({ src, alt, title }: { src: string; alt: string; title?: string }) {
  const reduced = useSyncExternalStore(subscribeMotion, () => window.matchMedia(REDUCED).matches, () => true);
  return (
    <span className="md-media">
      {VIDEO.test(src) ? (
        <video src={src} aria-label={alt} autoPlay={!reduced} controls={reduced} muted loop playsInline preload="metadata" />
      ) : (
        // Media comes from the API with unknown dimensions, so next/image cannot size it.
        // eslint-disable-next-line @next/next/no-img-element
        <img src={src} alt={alt} loading="lazy" />
      )}
      {title && <span className="md-caption">{title}</span>}
    </span>
  );
}

type HastNode = { type: string; tagName?: string; value?: string; properties?: { className?: unknown }; children?: HastNode[] };

/** The source of a ```diagram fence, or null for any other block. */
function diagramSource(pre?: HastNode): string | null {
  const code = pre?.children?.[0];
  const classes = code?.properties?.className;
  if (code?.tagName !== "code" || !Array.isArray(classes) || !classes.includes("language-diagram")) return null;
  return (code.children ?? []).map((c) => c.value ?? "").join("");
}

/**
 * Renders concept text written in Markdown:
 * - `[Pod](man:k8s-pod)` links to another page of the manual;
 * - `![alt](media:k8s/rollout.gif "caption")` shows an image, GIF or video from content/media;
 * - a ```diagram fence draws a diagram from YAML.
 */
export function Markdown({ text }: { text: string }) {
  const { locale } = useI18n();
  return (
    <div className="md">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        urlTransform={(url) => {
          if (url.startsWith(MAN)) return url;
          if (url.startsWith(MEDIA)) return `/api/v1/media/${url.slice(MEDIA.length)}`;
          return defaultUrlTransform(url);
        }}
        components={{
          a: ({ href = "", children }) =>
            href.startsWith(MAN) ? (
              <Link href={`/${locale}/man/${encodeURIComponent(href.slice(MAN.length))}`}>{children}</Link>
            ) : (
              <a href={href} target="_blank" rel="noreferrer">
                {children}
              </a>
            ),
          img: ({ src, alt, title }) => (typeof src === "string" ? <Media src={src} alt={alt ?? ""} title={title} /> : null),
          pre: ({ node, children }) => {
            const source = diagramSource(node as HastNode | undefined);
            if (source !== null) return <Diagram source={source} />;
            return (
              <div className="md-term">
                <div className="term-head">
                  <i />
                  <i />
                  <i />
                </div>
                <pre>{children}</pre>
              </div>
            );
          },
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
