"use client";

import { useEffect, useRef, useState } from "react";
import "@xterm/xterm/css/xterm.css";
import { useI18n } from "@/i18n/I18nProvider";

type State = "connecting" | "open" | "closed";

/** Browser terminal attached to the lab workspace through the terminal gateway. */
export function LabTerminal({ sessionId, onReconnect }: { sessionId: string; onReconnect: () => void }) {
  const { t } = useI18n();
  const ref = useRef<HTMLDivElement>(null);
  const [state, setState] = useState<State>("connecting");

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    let disposed = false;
    let ws: WebSocket | undefined;
    let observer: ResizeObserver | undefined;
    let dispose: (() => void) | undefined;

    (async () => {
      const [{ Terminal }, { FitAddon }] = await Promise.all([import("@xterm/xterm"), import("@xterm/addon-fit")]);
      if (disposed) return;
      const mono = getComputedStyle(document.documentElement).getPropertyValue("--font-jetbrains").trim();
      const term = new Terminal({
        cursorBlink: true,
        fontSize: 14,
        lineHeight: 1.25,
        fontFamily: `${mono || "JetBrains Mono"}, ui-monospace, Menlo, monospace`,
        theme: {
          background: "#0E1322",
          foreground: "#D9E0F2",
          cursor: "#4ADE80",
          selectionBackground: "#2E3858",
          black: "#0E1322",
          blue: "#8EA4FF",
          green: "#4ADE80",
          red: "#FF7C8C",
          yellow: "#FBBF24",
          cyan: "#67E8F9",
          magenta: "#C4B5FD",
          white: "#D9E0F2",
          brightBlack: "#76819F",
        },
      });
      const fit = new FitAddon();
      term.loadAddon(fit);
      term.open(el);
      fit.fit();
      dispose = () => term.dispose();

      const proto = location.protocol === "https:" ? "wss" : "ws";
      ws = new WebSocket(`${proto}://${location.host}/api/v1/terminal/${encodeURIComponent(sessionId)}`);
      ws.binaryType = "arraybuffer";
      const encoder = new TextEncoder();
      const sendSize = () => {
        if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ cols: term.cols, rows: term.rows }));
      };
      ws.onopen = () => {
        setState("open");
        sendSize();
        term.focus();
      };
      ws.onmessage = (e) => term.write(new Uint8Array(e.data as ArrayBuffer));
      ws.onclose = () => {
        if (!disposed) setState("closed");
      };
      term.onData((data) => {
        if (ws?.readyState === WebSocket.OPEN) ws.send(encoder.encode(data));
      });
      observer = new ResizeObserver(() => {
        fit.fit();
        sendSize();
      });
      observer.observe(el);
    })();

    return () => {
      disposed = true;
      observer?.disconnect();
      ws?.close();
      dispose?.();
    };
  }, [sessionId]);

  return (
    <div className="lab-term">
      <div className="term-head">
        <i />
        <i />
        <i />
        <span>learner@lab · {t.lab.terminal}</span>
        <b className={`term-state ${state}`}>
          {state === "open" ? "● live" : state === "connecting" ? t.lab.connecting : t.lab.disconnected}
        </b>
      </div>
      <div className="lab-term-body" ref={ref} />
      {state === "closed" && (
        <div className="lab-term-overlay">
          <span>{t.lab.disconnected}</span>
          <button className="btn sm" onClick={onReconnect}>
            {t.lab.reconnect}
          </button>
        </div>
      )}
    </div>
  );
}
