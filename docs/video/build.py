#!/usr/bin/env python3
"""LearnForge AI hackathon intro video builder.

Pipeline per language:
  1. Read scripts/script_<lang>.json
  2. POST narration to https://aiproxies.win/v1/audio/speech → audio/<lang>/<id>.mp3
  3. ffprobe each clip to get duration
  4. Render an SVG slide per scene → PNG via ImageMagick
  5. Build per-scene MP4 (image + audio + 0.4s pad)
  6. Concat all scenes → output/learnforge-intro-<lang>.mp4
"""

from __future__ import annotations

import json
import os
import subprocess
import sys
import urllib.request
from html import escape
from pathlib import Path

ROOT = Path(__file__).resolve().parent
SCRIPTS = ROOT / "scripts"
AUDIO = ROOT / "audio"
FRAMES = ROOT / "frames"
SCENES = ROOT / "scenes"
OUTPUT = ROOT / "output"
SCREENSHOTS = ROOT / "screenshots"
for d in (AUDIO, FRAMES, SCENES, OUTPUT):
    d.mkdir(parents=True, exist_ok=True)

API_BASE = "https://aiproxies.win/v1"
API_KEY = os.environ.get("AIPROXIES_KEY", "apwin_prod_7f3k9m2x8n4p1q6w")

W, H = 1920, 1080
TAIL_PAD_SEC = 0.45  # silent breathing room after each narration


# ---------- TTS ---------------------------------------------------------------

def tts_aiproxies(text: str, voice: str, model: str, out_path: Path) -> None:
    """Use https://aiproxies.win OpenAI-compatible /v1/audio/speech endpoint."""
    payload = json.dumps({
        "model": model,
        "input": text,
        "voice": voice,
        "response_format": "mp3",
    }).encode("utf-8")
    req = urllib.request.Request(
        f"{API_BASE}/audio/speech",
        data=payload,
        headers={
            "Authorization": f"Bearer {API_KEY}",
            "Content-Type": "application/json",
            "User-Agent": "learnforge-video/1.0",
        },
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=120) as resp:
        if resp.status != 200:
            raise RuntimeError(f"TTS failed {resp.status}: {resp.read()[:200]}")
        out_path.write_bytes(resp.read())


def tts_macos_say(text: str, voice: str, out_path: Path) -> None:
    """Use macOS `say` command (true native Vietnamese voice e.g. Linh)."""
    aiff = out_path.with_suffix(".aiff")
    subprocess.check_call(["say", "-v", voice, "-r", "175", "-o", str(aiff), text])
    subprocess.check_call([
        "ffmpeg", "-y", "-loglevel", "error", "-i", str(aiff),
        "-af", "loudnorm=I=-16:TP=-2:LRA=10",
        "-c:a", "libmp3lame", "-b:a", "192k", "-ar", "44100", "-ac", "2",
        str(out_path),
    ])
    aiff.unlink(missing_ok=True)


def tts(scene_text: str, voice: str, model: str, source: str, out_path: Path) -> None:
    if out_path.exists() and out_path.stat().st_size > 1000:
        return
    if source == "macos-say":
        tts_macos_say(scene_text, voice, out_path)
    else:
        tts_aiproxies(scene_text, voice, model, out_path)
    print(f"  tts[{source}/{voice}] → {out_path.name} ({out_path.stat().st_size//1024} KB)")


# ---------- ffprobe / ffmpeg --------------------------------------------------

def duration(path: Path) -> float:
    out = subprocess.check_output([
        "ffprobe", "-v", "error", "-show_entries", "format=duration",
        "-of", "default=noprint_wrappers=1:nokey=1", str(path),
    ])
    return float(out.strip())


# ---------- slide rendering ---------------------------------------------------

NAVY = "#132f5e"
NAVY_DEEP = "#0b1e40"
GREEN = "#7bc03b"
INDIGO = "#4f46e5"
INK = "#111827"
MUTED = "#4b5563"
LINE = "#e5e7eb"
SURFACE = "#f9fafb"
WHITE = "#ffffff"
SOFT = "#c9d5ec"

FONT = "Helvetica Neue, Helvetica, Arial, sans-serif"


def wrap_lines(text: str, max_chars: int) -> list[str]:
    words = text.split()
    lines: list[str] = []
    cur = ""
    for w in words:
        cand = (cur + " " + w).strip()
        if len(cand) <= max_chars:
            cur = cand
        else:
            if cur:
                lines.append(cur)
            cur = w
    if cur:
        lines.append(cur)
    return lines


def brand_mark(x: int, y: int, fill_a: str = GREEN, fill_b: str = WHITE, scale: float = 1.0) -> str:
    s = scale
    def cx(px): return x + int(px * s)
    def cy(py): return y + int(py * s)
    r = int(7 * s)
    line = int(2 * s)
    return f"""
  <g opacity="0.95">
    <line x1="{cx(10)}" y1="{cy(10)}" x2="{cx(40)}" y2="{cy(40)}" stroke="{fill_b}" stroke-width="{line}" stroke-opacity="0.45"/>
    <line x1="{cx(40)}" y1="{cy(10)}" x2="{cx(10)}" y2="{cy(40)}" stroke="{fill_b}" stroke-width="{line}" stroke-opacity="0.45"/>
    <line x1="{cx(10)}" y1="{cy(40)}" x2="{cx(40)}" y2="{cy(70)}" stroke="{fill_b}" stroke-width="{line}" stroke-opacity="0.45"/>
    <line x1="{cx(40)}" y1="{cy(40)}" x2="{cx(70)}" y2="{cy(70)}" stroke="{fill_b}" stroke-width="{line}" stroke-opacity="0.45"/>
    <circle cx="{cx(10)}" cy="{cy(10)}" r="{r}" fill="{fill_a}"/>
    <circle cx="{cx(40)}" cy="{cy(10)}" r="{r}" fill="{fill_b}"/>
    <circle cx="{cx(10)}" cy="{cy(40)}" r="{r}" fill="{fill_a}"/>
    <circle cx="{cx(40)}" cy="{cy(40)}" r="{r}" fill="{fill_b}"/>
    <circle cx="{cx(70)}" cy="{cy(40)}" r="{r}" fill="{fill_a}"/>
    <circle cx="{cx(10)}" cy="{cy(70)}" r="{r}" fill="{fill_b}"/>
    <circle cx="{cx(40)}" cy="{cy(70)}" r="{r}" fill="{fill_a}"/>
  </g>
"""


def svg_cover(scene: dict) -> str:
    title_lines = wrap_lines(scene["title"], 22)
    sub_lines = wrap_lines(scene["subtitle"], 36)
    title_svg = ""
    base_y = 620
    for i, line in enumerate(title_lines):
        title_svg += (
            f'<text x="160" y="{base_y + i*120}" font-family="{FONT}" '
            f'font-size="120" font-weight="800" fill="{WHITE}" letter-spacing="-3">{escape(line)}</text>'
        )
    sub_y = base_y + len(title_lines) * 120 + 40
    sub_svg = ""
    for i, line in enumerate(sub_lines):
        sub_svg += (
            f'<text x="160" y="{sub_y + i*52}" font-family="{FONT}" '
            f'font-size="42" font-weight="400" fill="{SOFT}">{escape(line)}</text>'
        )
    return f"""<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="{NAVY}"/>
      <stop offset="55%" stop-color="{NAVY_DEEP}"/>
      <stop offset="100%" stop-color="#1e1e3a"/>
    </linearGradient>
    <radialGradient id="orbA" cx="50%" cy="50%" r="50%">
      <stop offset="0%" stop-color="{GREEN}" stop-opacity="0.40"/>
      <stop offset="100%" stop-color="{GREEN}" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="orbB" cx="50%" cy="50%" r="50%">
      <stop offset="0%" stop-color="{INDIGO}" stop-opacity="0.45"/>
      <stop offset="100%" stop-color="{INDIGO}" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <rect width="{W}" height="{H}" fill="url(#bg)"/>
  <circle cx="1750" cy="-80" r="640" fill="url(#orbA)"/>
  <circle cx="-120" cy="1180" r="660" fill="url(#orbB)"/>

  <!-- brand -->
  {brand_mark(160, 130, GREEN, WHITE, scale=1.4)}
  <text x="290" y="170" font-family="{FONT}" font-size="32" font-weight="700" fill="{WHITE}" letter-spacing="2">LEARNFORGE AI</text>
  <text x="290" y="208" font-family="{FONT}" font-size="22" font-weight="500" fill="{SOFT}">Powered by ISO BPMS · GenAI Fund × Qwen × TASCO</text>

  <!-- kicker pill -->
  <rect x="160" y="430" rx="36" ry="36" width="380" height="68" fill="{GREEN}" fill-opacity="0.28"/>
  <text x="350" y="475" font-family="{FONT}" font-size="24" font-weight="700" fill="{WHITE}" letter-spacing="4" text-anchor="middle">{escape(scene['kicker'])}</text>

  {title_svg}
  {sub_svg}

  <!-- footer meta -->
  <line x1="160" y1="960" x2="{W-160}" y2="960" stroke="{WHITE}" stroke-opacity="0.18"/>
  <text x="160" y="1010" font-family="{FONT}" font-size="22" font-weight="600" fill="{WHITE}">{escape(scene['footer'])}</text>
  <text x="{W-160}" y="1010" font-family="{FONT}" font-size="22" font-weight="500" fill="{SOFT}" text-anchor="end">learnforge.isobpms.com</text>
</svg>"""


def svg_default(scene: dict) -> str:
    title_lines = wrap_lines(scene["title"], 28)
    sub_lines = wrap_lines(scene["subtitle"], 60)
    title_svg = ""
    base_y = 410
    for i, line in enumerate(title_lines):
        title_svg += (
            f'<text x="160" y="{base_y + i*96}" font-family="{FONT}" '
            f'font-size="92" font-weight="800" fill="{NAVY}" letter-spacing="-2">{escape(line)}</text>'
        )
    sub_y = base_y + len(title_lines) * 96 + 40
    sub_svg = ""
    for i, line in enumerate(sub_lines):
        sub_svg += (
            f'<text x="160" y="{sub_y + i*52}" font-family="{FONT}" '
            f'font-size="40" font-weight="400" fill="{MUTED}">{escape(line)}</text>'
        )
    return f"""<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}">
  <defs>
    <linearGradient id="topbar" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="{NAVY}"/>
      <stop offset="50%" stop-color="{INDIGO}"/>
      <stop offset="100%" stop-color="{GREEN}"/>
    </linearGradient>
  </defs>
  <rect width="{W}" height="{H}" fill="{WHITE}"/>
  <rect x="0" y="0" width="{W}" height="14" fill="url(#topbar)"/>

  <!-- brand row -->
  {brand_mark(160, 90, GREEN, NAVY, scale=1.0)}
  <text x="240" y="125" font-family="{FONT}" font-size="22" font-weight="700" fill="{NAVY}" letter-spacing="2">LEARNFORGE AI</text>
  <text x="240" y="156" font-family="{FONT}" font-size="18" font-weight="500" fill="{MUTED}">GenAI Fund × Qwen × TASCO Hackathon</text>

  <!-- kicker -->
  <rect x="160" y="290" rx="22" ry="22" width="280" height="54" fill="{GREEN}" fill-opacity="0.20"/>
  <text x="300" y="326" font-family="{FONT}" font-size="20" font-weight="700" fill="{NAVY}" letter-spacing="4" text-anchor="middle">{escape(scene['kicker'])}</text>

  {title_svg}
  {sub_svg}

  <!-- footer -->
  <line x1="160" y1="930" x2="{W-160}" y2="930" stroke="{LINE}"/>
  <text x="160" y="990" font-family="{FONT}" font-size="22" font-weight="600" fill="{NAVY}">{escape(scene['footer'])}</text>
  <text x="{W-160}" y="990" font-family="{FONT}" font-size="20" font-weight="500" fill="{MUTED}" text-anchor="end">learnforge.isobpms.com</text>

  <!-- accent right -->
  <circle cx="1740" cy="540" r="220" fill="{GREEN}" fill-opacity="0.10"/>
  <circle cx="1820" cy="380" r="120" fill="{INDIGO}" fill-opacity="0.10"/>
</svg>"""


def svg_close(scene: dict) -> str:
    title_lines = wrap_lines(scene["title"], 26)
    sub_lines = wrap_lines(scene["subtitle"], 52)
    title_svg = ""
    base_y = 560
    for i, line in enumerate(title_lines):
        title_svg += (
            f'<text x="160" y="{base_y + i*112}" font-family="{FONT}" '
            f'font-size="108" font-weight="800" fill="{WHITE}" letter-spacing="-3">{escape(line)}</text>'
        )
    sub_y = base_y + len(title_lines) * 112 + 50
    sub_svg = ""
    for i, line in enumerate(sub_lines):
        sub_svg += (
            f'<text x="160" y="{sub_y + i*48}" font-family="{FONT}" '
            f'font-size="36" font-weight="500" fill="{SOFT}">{escape(line)}</text>'
        )
    return f"""<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}">
  <defs>
    <linearGradient id="bg2" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="{NAVY}"/>
      <stop offset="100%" stop-color="{NAVY_DEEP}"/>
    </linearGradient>
    <radialGradient id="orbC" cx="50%" cy="50%" r="50%">
      <stop offset="0%" stop-color="{GREEN}" stop-opacity="0.45"/>
      <stop offset="100%" stop-color="{GREEN}" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <rect width="{W}" height="{H}" fill="url(#bg2)"/>
  <circle cx="1700" cy="900" r="680" fill="url(#orbC)"/>

  {brand_mark(160, 130, GREEN, WHITE, scale=1.2)}
  <text x="270" y="166" font-family="{FONT}" font-size="28" font-weight="700" fill="{WHITE}" letter-spacing="2">LEARNFORGE AI</text>
  <text x="270" y="200" font-family="{FONT}" font-size="20" font-weight="500" fill="{SOFT}">Built by NetADX AI · for TASCO Vietnam</text>

  <rect x="160" y="380" rx="30" ry="30" width="420" height="64" fill="{GREEN}" fill-opacity="0.32"/>
  <text x="370" y="423" font-family="{FONT}" font-size="22" font-weight="700" fill="{WHITE}" letter-spacing="4" text-anchor="middle">{escape(scene['kicker'])}</text>

  {title_svg}
  {sub_svg}

  <line x1="160" y1="960" x2="{W-160}" y2="960" stroke="{WHITE}" stroke-opacity="0.18"/>
  <text x="160" y="1010" font-family="{FONT}" font-size="22" font-weight="600" fill="{WHITE}">{escape(scene['footer'])}</text>
  <text x="{W-160}" y="1010" font-family="{FONT}" font-size="22" font-weight="500" fill="{SOFT}" text-anchor="end">hoanganhhung.vp@gmail.com</text>
</svg>"""


def render_screenshot_scene(scene: dict, png_path: Path) -> None:
    """Composite a real app screenshot with a brand caption banner + kicker pill."""
    src = SCREENSHOTS / scene["screenshot"]
    if not src.exists():
        raise FileNotFoundError(f"screenshot not found: {src}")
    caption = scene.get("caption", "")
    kicker = scene.get("kicker", "")
    cap_lines = wrap_lines(caption, 72)

    # Build SVG overlay with transparent background, render then composite over screenshot
    cap_svg_lines = ""
    for i, line in enumerate(cap_lines):
        cap_svg_lines += (
            f'<text x="80" y="{970 + i*46}" font-family="{FONT}" '
            f'font-size="34" font-weight="700" fill="{WHITE}">{escape(line)}</text>'
        )
    overlay_svg = f"""<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}">
  <defs>
    <linearGradient id="topband" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="{NAVY}"/>
      <stop offset="50%" stop-color="{INDIGO}"/>
      <stop offset="100%" stop-color="{GREEN}"/>
    </linearGradient>
    <linearGradient id="capshade" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="{NAVY_DEEP}" stop-opacity="0"/>
      <stop offset="50%" stop-color="{NAVY_DEEP}" stop-opacity="0.85"/>
      <stop offset="100%" stop-color="{NAVY_DEEP}" stop-opacity="0.97"/>
    </linearGradient>
  </defs>
  <rect x="0" y="0" width="{W}" height="14" fill="url(#topband)"/>

  <!-- top brand pill -->
  <rect x="60" y="42" rx="32" ry="32" width="540" height="64" fill="{NAVY_DEEP}" fill-opacity="0.88"/>
  {brand_mark(75, 53, GREEN, WHITE, scale=0.78)}
  <text x="135" y="78" font-family="{FONT}" font-size="20" font-weight="700" fill="{WHITE}" letter-spacing="2">LEARNFORGE AI</text>
  <text x="135" y="100" font-family="{FONT}" font-size="14" font-weight="500" fill="{SOFT}">GenAI Fund × Qwen × TASCO Hackathon</text>

  <!-- kicker pill (top right) -->
  <rect x="{W-60-440}" y="42" rx="32" ry="32" width="440" height="64" fill="{GREEN}" fill-opacity="0.92"/>
  <text x="{W-60-220}" y="83" font-family="{FONT}" font-size="22" font-weight="700" fill="{NAVY_DEEP}" letter-spacing="3" text-anchor="middle">{escape(kicker)}</text>

  <!-- bottom caption shade -->
  <rect x="0" y="880" width="{W}" height="200" fill="url(#capshade)"/>
  {cap_svg_lines}
  <text x="{W-80}" y="1050" font-family="{FONT}" font-size="20" font-weight="500" fill="{SOFT}" text-anchor="end">learnforge.isobpms.com</text>
</svg>"""

    overlay_svg_path = png_path.with_suffix(".overlay.svg")
    overlay_png = png_path.with_suffix(".overlay.png")
    overlay_svg_path.write_text(overlay_svg, encoding="utf-8")
    subprocess.check_call([
        "rsvg-convert", "-w", str(W), "-h", str(H),
        "-o", str(overlay_png), str(overlay_svg_path),
    ])
    # composite: screenshot resized to fit, then overlay on top
    subprocess.check_call([
        "magick", str(src), "-resize", f"{W}x{H}^", "-gravity", "center",
        "-extent", f"{W}x{H}", str(overlay_png), "-composite", str(png_path),
    ])
    overlay_png.unlink(missing_ok=True)
    overlay_svg_path.unlink(missing_ok=True)


def render_slide(scene: dict, png_path: Path) -> None:
    style = scene.get("style", "default")
    if style == "screenshot":
        render_screenshot_scene(scene, png_path)
        return
    if style == "cover":
        svg = svg_cover(scene)
    elif style == "close":
        svg = svg_close(scene)
    else:
        svg = svg_default(scene)
    svg_path = png_path.with_suffix(".svg")
    svg_path.write_text(svg, encoding="utf-8")
    subprocess.check_call([
        "rsvg-convert", "-w", str(W), "-h", str(H),
        "-o", str(png_path), str(svg_path),
    ])


# ---------- per-scene MP4 -----------------------------------------------------

def build_scene_clip(image: Path, audio: Path, out: Path) -> None:
    dur = duration(audio) + TAIL_PAD_SEC
    cmd = [
        "ffmpeg", "-y", "-loglevel", "error",
        "-loop", "1", "-framerate", "30", "-i", str(image),
        "-i", str(audio),
        "-filter_complex",
        f"[1:a]apad=pad_dur={TAIL_PAD_SEC}[a];[0:v]format=yuv420p,scale={W}:{H}[v]",
        "-map", "[v]", "-map", "[a]",
        "-c:v", "libx264", "-preset", "medium", "-crf", "20",
        "-c:a", "aac", "-b:a", "192k", "-ar", "44100", "-ac", "2",
        "-t", f"{dur:.3f}",
        "-shortest",
        "-pix_fmt", "yuv420p",
        str(out),
    ]
    subprocess.check_call(cmd)


def concat_clips(clips: list[Path], out: Path) -> None:
    list_path = out.with_suffix(".txt")
    list_path.write_text("\n".join(f"file '{c.as_posix()}'" for c in clips), encoding="utf-8")
    subprocess.check_call([
        "ffmpeg", "-y", "-loglevel", "error",
        "-f", "concat", "-safe", "0", "-i", str(list_path),
        "-c", "copy", str(out),
    ])


# ---------- main per-language -------------------------------------------------

def build_language(lang: str) -> Path:
    script_path = SCRIPTS / f"script_{lang}.json"
    script = json.loads(script_path.read_text(encoding="utf-8"))
    voice = script["voice"]
    model = script["model"]
    source = script.get("source", "aiproxies")
    audio_dir = AUDIO / lang
    frame_dir = FRAMES / lang
    scene_dir = SCENES / lang
    for d in (audio_dir, frame_dir, scene_dir):
        d.mkdir(parents=True, exist_ok=True)

    print(f"\n=== Building {lang.upper()} ===")
    clip_paths = []
    for scene in script["scenes"]:
        sid = scene["id"]
        label = scene.get("title") or scene.get("caption") or scene.get("screenshot", "")
        print(f"[{lang}/{sid}] {label}")
        audio_path = audio_dir / f"{sid}.mp3"
        tts(scene["narration"], voice, model, source, audio_path)
        png_path = frame_dir / f"{sid}.png"
        render_slide(scene, png_path)
        clip_path = scene_dir / f"{sid}.mp4"
        build_scene_clip(png_path, audio_path, clip_path)
        clip_paths.append(clip_path)

    out = OUTPUT / f"learnforge-intro-{lang}.mp4"
    concat_clips(clip_paths, out)
    print(f"\n→ {out}  ({duration(out):.1f}s, {out.stat().st_size//1024} KB)")
    return out


if __name__ == "__main__":
    langs = sys.argv[1:] or ["en", "vi"]
    for lang in langs:
        build_language(lang)
