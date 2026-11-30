#!/usr/bin/env python3
"""Renders a scripted terminal session (.cast) to an animated GIF for the manual.

Usage: python3 hack/termgif.py content/media/kubernetes/crashloop.cast [...]
Writes the GIF next to each .cast file. Needs Pillow (pip install pillow).

A .cast file is plain text, one instruction per line:

    # title: kubectl get pods -w      window title
    # rows: 16                        terminal height in lines (default 12)
    $ kubectl get pods                a command, typed character by character
    NAME   READY   STATUS             output, shown at once
    web    0/1     [red]Error[/]      [red] [green] [amber] [blue] [dim] color a span
    @1.5                              wait 1.5 seconds
    clear                             clear the screen

The last frame is held for 3 seconds before the GIF loops.
"""

import re
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

# Terminal palette from web/src/styles/tokens.css.
BG = (14, 19, 34)
BAR = (22, 28, 48)
FG = (217, 224, 242)
COLORS = {
    "red": (255, 124, 140),
    "green": (74, 222, 128),
    "amber": (251, 191, 36),
    "blue": (142, 164, 255),
    "dim": (118, 129, 159),
}
DOTS = [(255, 95, 87), (254, 188, 46), (40, 200, 64)]

FONT_PATHS = [
    "/usr/share/fonts/truetype/jetbrains-mono/JetBrainsMono-Regular.ttf",
    "/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf",
    "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
]
SIZE = 15
LINE_H = 22
PAD = 18
BAR_H = 34
COLS = 82
ROWS = 12
TYPE_MS = 45
SPAN = re.compile(r"\[(red|green|amber|blue|dim)\](.*?)\[/\]")


def font():
    for p in FONT_PATHS:
        if Path(p).exists():
            return ImageFont.truetype(p, SIZE)
    sys.exit("no monospace font found; install fonts-liberation")


def spans(line):
    """Splits a line into (text, color) pieces."""
    out, pos = [], 0
    for m in SPAN.finditer(line):
        if m.start() > pos:
            out.append((line[pos:m.start()], FG))
        out.append((m.group(2), COLORS[m.group(1)]))
        pos = m.end()
    out.append((line[pos:], FG))
    return out


class Screen:
    def __init__(self, title, fnt, rows=ROWS):
        self.title, self.font, self.rows = title, fnt, rows
        self.char_w = fnt.getbbox("M")[2]
        self.w = PAD * 2 + self.char_w * COLS
        self.h = BAR_H + PAD * 2 + LINE_H * rows
        self.lines = []
        self.frames, self.durations = [], []

    def render(self, cursor=True):
        img = Image.new("RGB", (self.w, self.h), BG)
        d = ImageDraw.Draw(img)
        d.rectangle([0, 0, self.w, BAR_H], fill=BAR)
        for i, c in enumerate(DOTS):
            x = PAD + i * 18
            d.ellipse([x, BAR_H / 2 - 5, x + 10, BAR_H / 2 + 5], fill=c)
        d.text((PAD + 64, BAR_H / 2), self.title, font=self.font, fill=COLORS["dim"], anchor="lm")
        visible = self.lines[-self.rows:]
        for row, line in enumerate(visible):
            x, y = PAD, BAR_H + PAD + row * LINE_H
            for text, color in spans(line):
                d.text((x, y), text, font=self.font, fill=color)
                x += self.char_w * len(text)
            if cursor and row == len(visible) - 1:
                d.rectangle([x + 1, y + 2, x + self.char_w - 1, y + LINE_H - 4], fill=FG)
        return img

    def snap(self, ms, cursor=True):
        frame = self.render(cursor)
        if self.frames and frame.tobytes() == self.frames[-1].tobytes():
            self.durations[-1] += ms
            return
        self.frames.append(frame)
        self.durations.append(ms)


def play(cast, fnt):
    lines = cast.read_text().splitlines()
    title = next((l.split(":", 1)[1].strip() for l in lines if l.startswith("# title:")), cast.stem)
    rows = next((int(l.split(":", 1)[1]) for l in lines if l.startswith("# rows:")), ROWS)
    s = Screen(title, fnt, rows)
    s.lines.append("[green]$[/] ")
    s.snap(600)
    for line in lines:
        if line.startswith("#"):
            continue
        if line.startswith("@"):
            s.snap(int(float(line[1:]) * 1000))
        elif line == "clear":
            s.lines = ["[green]$[/] "]
            s.snap(300)
        elif line.startswith("$ "):
            if s.lines and s.lines[-1] == "":
                s.lines[-1] = "[green]$[/] "  # the previous command printed nothing
            elif s.lines and s.lines[-1] != "[green]$[/] ":
                s.lines.append("[green]$[/] ")
            for ch in line[2:]:
                s.lines[-1] += ch
                s.snap(TYPE_MS)
            s.snap(400)
            s.lines.append("")
        else:
            if s.lines and s.lines[-1] == "":
                s.lines[-1] = line
            else:
                s.lines.append(line)
            s.snap(120, cursor=False)
    prompt = "[green]$[/] "
    if s.lines and s.lines[-1] == "":
        s.lines[-1] = prompt
    elif s.lines[-1] != prompt:
        s.lines.append(prompt)
    s.snap(3000)
    return s


def main(paths):
    fnt = font()
    for p in map(Path, paths):
        s = play(p, fnt)
        out = p.with_suffix(".gif")
        frames = [f.quantize(colors=64, method=Image.Quantize.MEDIANCUT) for f in s.frames]
        frames[0].save(out, save_all=True, append_images=frames[1:], duration=s.durations, loop=0, optimize=True, disposal=1)
        print(f"{out}: {len(frames)} frames, {out.stat().st_size // 1024} KiB")


if __name__ == "__main__":
    if len(sys.argv) < 2:
        sys.exit(__doc__)
    main(sys.argv[1:])
