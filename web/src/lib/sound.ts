let ctx: AudioContext | null = null;
let enabled = true;

export function setSoundEnabled(on: boolean) {
  enabled = on;
}

function tone(freq: number, t0: number, dur: number, type: OscillatorType = "sine", gain = 0.16) {
  if (!enabled || typeof window === "undefined") return;
  try {
    ctx ??= new AudioContext();
    const o = ctx.createOscillator();
    const g = ctx.createGain();
    o.type = type;
    o.frequency.value = freq;
    const t = ctx.currentTime + t0;
    g.gain.setValueAtTime(0, t);
    g.gain.linearRampToValueAtTime(gain, t + 0.015);
    g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    o.connect(g).connect(ctx.destination);
    o.start(t);
    o.stop(t + dur + 0.02);
  } catch {
    // Audio is a nicety; ignore browsers that refuse it.
  }
}

export const sfx = {
  tap: () => tone(520, 0, 0.05, "triangle", 0.06),
  ok: () => {
    tone(660, 0, 0.14);
    tone(990, 0.09, 0.22);
  },
  bad: () => {
    tone(180, 0, 0.22, "square", 0.07);
    tone(140, 0.1, 0.25, "square", 0.06);
  },
  win: () => [523, 659, 784, 1047].forEach((f, i) => tone(f, i * 0.11, 0.3, "triangle", 0.14)),
};
