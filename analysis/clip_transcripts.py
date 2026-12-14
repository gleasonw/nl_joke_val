# /// script
# requires-python = ">=3.11"
# dependencies = [
#   "psycopg[binary]>=3.1",
#   "httpx>=0.27",
#   "numpy>=1.26",
#   "yt-dlp>=2024.10",
#   "faster-whisper>=1.0",
# ]
# ///
"""Transcripts around each dashboard spike, to check by reading whether the
chosen clip holds the statement chat reacted to.

For every ⚡ spike (each stream's top emotes, their best peak, picked exactly as
the dashboard does) this downloads three of the bot's clips:

  before  - made two ticks (~20s) before the chosen clip
  chosen  - the clip the dashboard shows
  after   - made one tick (~10s) after it

and finds where `chosen` and `after` sit relative to `before` by matching their
audio. That measures, rather than assumes, how a clip's footage moves with the
time it was made: if footage is anchored to the API call, `chosen` starts about
20s into `before`. `before` and `after` then cover one ~60s stretch, which is
transcribed with word timestamps, with the chosen clip's span marked.

Usage (needs the internet for Twitch and the Whisper model):
  DATABASE_URL=... uv run analysis/clip_transcripts.py --days 400 --out out

Writes transcripts.md (for reading) and transcripts.json.
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import time
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass
from datetime import datetime, timedelta
from pathlib import Path

import numpy as np
import psycopg

sys.path.insert(0, str(Path(__file__).resolve().parent))
import clip_coverage as cc  # noqa: E402

SR = 16000  # whisper's sample rate
ALIGN_SR = 4000  # alignment resolution: 0.25 ms
MIN_OVERLAP = 5.0  # seconds of shared audio needed to trust an alignment


@dataclass
class Placed:
    clip_id: str
    made_at: datetime
    offset: float | None  # seconds after the start of `before`, measured
    expected: float  # same, if footage moves 1:1 with creation time
    corr: float | None  # normalized correlation at the best offset
    duration: float


def download(clip_id: str, folder: Path) -> Path | None:
    import yt_dlp

    target = folder / f"{clip_id}.mp4"
    if target.exists():
        return target
    opts = {"outtmpl": str(target), "format": "worst[ext=mp4]/worst", "quiet": True, "no_warnings": True}
    for attempt in range(3):
        try:
            with yt_dlp.YoutubeDL(opts) as ydl:
                ydl.download([f"https://clips.twitch.tv/{clip_id}"])
            return target if target.exists() else None
        except Exception as e:  # noqa: BLE001 - report and move on
            print(f"download {clip_id} failed ({attempt + 1}/3): {e}", file=sys.stderr)
            time.sleep(2 * (attempt + 1))
    return None


def load_audio(path: Path) -> np.ndarray:
    """Mono float32 at SR, via the ffmpeg CLI (faster-whisper's own decoder
    breaks with current PyAV releases)."""
    raw = subprocess.run(
        ["ffmpeg", "-nostdin", "-loglevel", "error", "-i", str(path), "-vn", "-ac", "1", "-ar", str(SR), "-f", "f32le", "-"],
        check=True, capture_output=True,
    ).stdout
    return np.frombuffer(raw, dtype=np.float32).copy()


def decimate(audio: np.ndarray) -> np.ndarray:
    step = SR // ALIGN_SR
    n = len(audio) // step * step
    return audio[:n].reshape(-1, step).mean(axis=1)


def align(ref: np.ndarray, other: np.ndarray) -> tuple[float | None, float | None]:
    """Seconds into `ref` where `other` starts (other[t] ~ ref[t + lag]), with
    the normalized correlation there. Only lags >= 0: `other` was made later."""
    r, o = decimate(ref), decimate(other)
    if len(r) == 0 or len(o) == 0:
        return None, None
    n = 1 << int(np.ceil(np.log2(len(r) + len(o))))
    raw = np.fft.irfft(np.fft.rfft(r, n) * np.conj(np.fft.rfft(o, n)), n)[: len(r)]
    # normalize each lag by the energy of the overlapping parts
    r_energy = np.concatenate([[0.0], np.cumsum(r * r)])
    o_energy = np.concatenate([[0.0], np.cumsum(o * o)])
    lags = np.arange(len(r))
    overlap = np.minimum(len(o), len(r) - lags)
    denom = np.sqrt((r_energy[lags + overlap] - r_energy[lags]) * o_energy[overlap]) + 1e-9
    corr = raw / denom
    corr[overlap < MIN_OVERLAP * ALIGN_SR] = -1
    best = int(np.argmax(corr))
    if corr[best] <= 0:
        return None, None
    return best / ALIGN_SR, float(corr[best])


def clip_at(p: cc.Peak, ticks_from_chosen: int) -> tuple[datetime, str] | None:
    times = [t for t, _ in p.neighbours]
    if p.chosen_row not in times:
        return None
    i = times.index(p.chosen_row) + ticks_from_chosen
    return p.neighbours[i] if 0 <= i < len(p.neighbours) else None


def transcribe(model, audio: np.ndarray) -> list[dict]:
    segments, _ = model.transcribe(audio, language="en", word_timestamps=True, vad_filter=False, beam_size=5)
    words = [w for s in segments for w in (s.words or [])]
    # lines that break at pauses or every ~4s, so timing stays readable
    lines, current = [], []
    for w in words:
        if current and (w.start - current[-1].end > 0.7 or w.end - current[0].start > 4.0):
            lines.append(current)
            current = []
        current.append(w)
    if current:
        lines.append(current)
    return [{"start": l[0].start, "end": l[-1].end, "text": "".join(w.word for w in l).strip()} for l in lines]


def process(p: cc.Peak, folder: Path, model) -> dict:
    before, after = clip_at(p, -2), clip_at(p, +1)
    out: dict = {
        "day": p.day, "emote": p.emote, "busiest_row": p.busiest_row.isoformat(),
        "onset_row": p.onset_row.isoformat(), "chosen_row": p.chosen_row.isoformat(),
        "chosen_clip": p.chosen_clip,
        "series": [((t - p.chosen_row).total_seconds(), v) for t, v in p.series],
    }
    if not before or not after:
        out["error"] = "no clip two ticks before or one tick after"
        return out
    paths = {name: download(cid, folder) for name, cid in
             (("before", before[1]), ("chosen", p.chosen_clip), ("after", after[1]))}
    if not all(paths.values()):
        out["error"] = "download failed: " + ", ".join(k for k, v in paths.items() if not v)
        return out
    audio = {k: load_audio(v) for k, v in paths.items()}

    placed = {"before": Placed(before[1], before[0], 0.0, 0.0, 1.0, len(audio["before"]) / SR)}
    # chosen overlaps before by ~10s; after barely overlaps before, so it is
    # placed against chosen (~20s overlap) and the offsets chained
    offset, corr = align(audio["before"], audio["chosen"])
    placed["chosen"] = Placed(p.chosen_clip, p.chosen_row, offset, (p.chosen_row - before[0]).total_seconds(),
                              corr, len(audio["chosen"]) / SR)
    step, corr = align(audio["chosen"], audio["after"])
    placed["after"] = Placed(after[1], after[0], offset + step if offset is not None and step is not None else None,
                             (after[0] - before[0]).total_seconds(), corr, len(audio["after"]) / SR)
    out["clips"] = {k: {**v.__dict__, "made_at": v.made_at.isoformat()} for k, v in placed.items()}

    # stitch: all of `before`, then `after` from where `before` stops. Use the
    # measured offset when the match is convincing, else the creation times.
    a = placed["after"]
    after_at = a.offset if a.offset is not None and (a.corr or 0) > 0.5 else a.expected
    cut = int(after_at * SR)
    b_audio = audio["before"]
    if cut <= len(b_audio):
        stitched = np.concatenate([b_audio, audio["after"][len(b_audio) - cut:]])
    else:
        stitched = np.concatenate([b_audio, np.zeros(cut - len(b_audio), dtype=b_audio.dtype), audio["after"]])
        out["gap"] = (cut - len(b_audio)) / SR
    c = placed["chosen"]
    chosen_at = c.offset if c.offset is not None and (c.corr or 0) > 0.5 else c.expected
    out["chosen_span"] = [chosen_at, chosen_at + c.duration]
    out["timeline_length"] = len(stitched) / SR
    out["lines"] = transcribe(model, stitched)
    return out


def render(results: list[dict]) -> str:
    out = ["# Spike transcripts\n",
           "Each timeline starts at the beginning of the clip made two ticks before the chosen one and runs "
           "through the clip made one tick after it. ▶ marks lines inside the chosen clip (the one the "
           "dashboard shows). The chat row gives the emote's count per 10s tick, labelled by seconds "
           "relative to the moment the chosen clip was made.\n"]
    aligned = [r for r in results if "clips" in r]
    for name in ("chosen", "after"):
        diffs = [r["clips"][name]["offset"] - r["clips"][name]["expected"] for r in aligned
                 if r["clips"][name]["offset"] is not None and (r["clips"][name]["corr"] or 0) > 0.5]
        weak = sum(1 for r in aligned if r["clips"][name]["offset"] is None or (r["clips"][name]["corr"] or 0) <= 0.5)
        if diffs:
            d = sorted(diffs)
            out.append(f"- `{name}` clip, measured minus expected offset: p10 {d[len(d) // 10]:+.2f}s · "
                       f"median {d[len(d) // 2]:+.2f}s · p90 {d[len(d) * 9 // 10]:+.2f}s "
                       f"({len(d)} aligned, {weak} weak/no match)")
    out.append("")
    for r in results:
        out.append(f"## {r['day']} · {r['emote']} · chosen clip made {r['chosen_row'][11:19]} UTC\n")
        chat = " · ".join(f"{t:+.0f}s:{v}" for t, v in r["series"])
        out.append(f"chat ({r['emote']} per 10s): {chat}\n")
        if "error" in r:
            out.append(f"_{r['error']}_\n")
            continue
        cl = r["clips"]
        out.append("clips: " + " · ".join(
            f"{k} https://clips.twitch.tv/{v['clip_id']} (at {v['offset'] if v['offset'] is not None else float('nan'):.1f}s, "
            f"expected {v['expected']:.1f}s, corr {v['corr'] if v['corr'] is not None else float('nan'):.2f})"
            for k, v in cl.items()))
        span = r["chosen_span"]
        out.append(f"\nchosen clip covers {span[0]:.1f}–{span[1]:.1f}s of {r['timeline_length']:.0f}s"
                   + (f" (gap of {r['gap']:.1f}s before the after clip)" if r.get("gap") else "") + "\n")
        out.append("```")
        for line in r["lines"]:
            inside = span[0] <= (line["start"] + line["end"]) / 2 <= span[1]
            out.append(f"{'▶' if inside else ' '} {line['start']:5.1f}  {line['text']}")
        out.append("```\n")
    return "\n".join(out)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--days", type=int, default=400)
    parser.add_argument("--emotes-per-stream", type=int, default=cc.DASHBOARD_SPIKE_EMOTES)
    parser.add_argument("--model", default="small.en")
    parser.add_argument("--limit", type=int, default=0, help="only the latest N spikes")
    parser.add_argument("--out", type=Path, default=Path("transcripts_out"))
    args = parser.parse_args()

    dsn = os.environ.get("DATABASE_URL")
    if not dsn:
        sys.exit("DATABASE_URL is required")
    with psycopg.connect(dsn) as conn:
        conn.read_only = True
        peaks, _ = cc.collect(conn, args.days, args.emotes_per_stream, 1)
    spikes = sorted((p for p in peaks if p.chosen_clip), key=lambda p: p.chosen_row, reverse=True)
    if args.limit:
        spikes = spikes[: args.limit]
    print(f"{len(spikes)} spikes", file=sys.stderr)

    folder = args.out / "clips"
    folder.mkdir(parents=True, exist_ok=True)
    wanted = {cid for p in spikes for c in (clip_at(p, -2), clip_at(p, +1)) if c for cid in [c[1]]}
    wanted |= {p.chosen_clip for p in spikes}
    with ThreadPoolExecutor(8) as pool:
        got = sum(1 for path in pool.map(lambda c: download(c, folder), sorted(wanted)) if path)
    print(f"downloaded {got}/{len(wanted)} clips", file=sys.stderr)

    from faster_whisper import WhisperModel

    model = WhisperModel(args.model, device="cpu", compute_type="int8", cpu_threads=os.cpu_count() or 4)
    results = []
    for i, p in enumerate(spikes, start=1):
        started = time.time()
        try:
            results.append(process(p, folder, model))
        except Exception as e:  # noqa: BLE001 - keep going, report it
            results.append({"day": p.day, "emote": p.emote, "chosen_row": p.chosen_row.isoformat(),
                            "series": [], "error": f"{type(e).__name__}: {e}"})
        print(f"[{i}/{len(spikes)}] {p.day} {p.emote} in {time.time() - started:.0f}s", file=sys.stderr)
        (args.out / "transcripts.json").write_text(json.dumps(results, indent=1, default=str))
        (args.out / "transcripts.md").write_text(render(results))
    print("TRANSCRIPTS_DONE", file=sys.stderr)


if __name__ == "__main__":
    main()
