# /// script
# requires-python = ">=3.11"
# dependencies = ["psycopg[binary]>=3.1", "httpx>=0.27"]
# ///
"""Clip coverage: do the clips we show contain the moment chat reacted to?

Read-only against the database. Reproduces the main dashboard's choices in
Python and runs three checks:

  1. availability  - does each emote peak get a real clip at all?
  2. chart lag     - how far is the smoothed chart's peak from the real peak,
                     and what clip does clicking that peak pull?
  3. coverage      - using Twitch's clip metadata (vod_offset + the VOD's start
                     time), does the clip's footage contain the trigger: the
                     statement/event just before chat's reaction began?

Usage:
  DATABASE_URL=... uv run analysis/clip_coverage.py --days 45
  # check 3 also needs an app token's credentials (read-only, never refreshes
  # the bot's user token):
  TWITCH_CLIENT_ID=... TWITCH_CLIENT_SECRET=... uv run analysis/clip_coverage.py

Writes report.md and peaks.csv into --out.

How the trigger is estimated. Every 10s the bot saves one row per emote with
the messages counted in the previous 10s and creates a clip right then. For
each peak we find the burst onset: walking back from the busiest row, the
earliest row still well above the pre-peak baseline. Chat started reacting
somewhere in that row's 10s window, so the reaction began at about
onset_row - 10s. Viewers see the stream a few seconds after it happens and need
a moment to react, so the trigger ended around (reaction start - LAG). A clip
"covers" the trigger when its footage spans [trigger_end - SETUP, trigger_end]:
SETUP=0 asks only for the punchline, larger values ask for the statement
leading up to it.
"""

from __future__ import annotations

import argparse
import csv
import os
import statistics
import sys
from bisect import bisect_left, bisect_right
from collections import defaultdict
from dataclasses import dataclass, field, asdict
from datetime import datetime, timedelta, timezone
from pathlib import Path

import httpx
import psycopg

NO_CLIP = "no_clip"
TICK = timedelta(seconds=10)

# mirrors api/clips.go
ROLLING_WINDOW = timedelta(seconds=25)  # dashboard spikes use grouping "25 seconds"
NMS_WINDOW = timedelta(minutes=1)  # likelyBitLength
CLIP_PICK_BEFORE = timedelta(seconds=25)
CLIP_PICK_AFTER = timedelta(seconds=1)
NEAREST_CLIP_MIN = timedelta(seconds=8)  # selectNearestClip
NEAREST_CLIP_MAX = timedelta(seconds=23)

# mirrors app/src/routes/index.lazy.tsx
DASHBOARD_SPIKE_EMOTES = 4
HISTORICAL_ROLLING_AVERAGE = 5  # ROWS BETWEEN 5 PRECEDING AND CURRENT ROW
LIVE_ROLLING_AVERAGE = 2

# trigger model
DEFAULT_LAG = 5.0  # seconds from the trigger to chat starting to react
LAG_SWEEP = [0.0, 5.0, 10.0]
SETUP_SWEEP = [0.0, 10.0, 20.0]
ONSET_FRACTION = 0.25  # onset rows are above baseline + 25% of the rise
ONSET_LOOKBACK = timedelta(seconds=90)
# ticks around a peak whose clips we look up (the onset can be up to 90s back)
NEIGHBOURS_BEFORE = timedelta(seconds=100)
NEIGHBOURS_AFTER = timedelta(seconds=60)
EDGE_TICKS = 15  # clips per stream looked up at the stream's end


@dataclass
class Row:
    t: datetime
    value: int  # COALESCE(chatters, count), what peaks are ranked by
    count: int  # raw messages, what the chart plots
    clip_id: str


@dataclass
class ClipGeom:
    start: datetime
    end: datetime
    twitch_created: datetime
    video_id: str
    video_start: datetime


@dataclass
class Peak:
    day: str
    emote: str
    emote_rank: int  # 1 = the day's most used emote
    peak_rank: int  # 1 = the dashboard's spike for this emote
    peak_time: datetime  # end of the 25s rolling window
    rolling_sum: int
    busiest_row: datetime
    onset_row: datetime
    baseline: float
    chosen_row: datetime | None = None
    chosen_clip: str | None = None
    # check 2
    raw_peak_minute: datetime | None = None
    smooth5_peak_minute: datetime | None = None
    smooth2_peak_minute: datetime | None = None
    click_raw_clip: str | None = None
    click_raw_row: datetime | None = None
    click_smooth5_clip: str | None = None
    click_smooth5_row: datetime | None = None
    # ticks around the peak that have clips, for "what if we picked another one"
    neighbours: list[tuple[datetime, str]] = field(default_factory=list)
    # this emote's 10s rows around the peak (time, value), for showing the reaction
    series: list[tuple[datetime, int]] = field(default_factory=list)

    @property
    def reaction_start(self) -> datetime:
        return self.onset_row - TICK

    def trigger_end(self, lag: float) -> datetime:
        return self.reaction_start - timedelta(seconds=lag)


# ---------------------------------------------------------------- database


def stream_days(conn, days: int) -> list[str]:
    rows = conn.execute(
        """
        SELECT (created_at AT TIME ZONE 'UTC')::date AS day, count(DISTINCT created_at) AS ticks
        FROM emote_counts
        WHERE created_at >= now() - make_interval(days => %s)
        GROUP BY 1
        HAVING count(DISTINCT created_at) > 360  -- at least an hour of stream
        ORDER BY 1
        """,
        (days,),
    ).fetchall()
    return [str(r[0]) for r in rows]


def day_bounds(day: str) -> tuple[datetime, datetime]:
    start = datetime.fromisoformat(day).replace(tzinfo=timezone.utc)
    return start, start + timedelta(days=1)


def top_emotes(conn, day: str, limit: int) -> list[tuple[int, str]]:
    start, end = day_bounds(day)
    return conn.execute(
        """
        SELECT ec.emote_id, e.code
        FROM emote_counts ec JOIN emotes e ON e.id = ec.emote_id
        WHERE ec.created_at >= %s AND ec.created_at < %s AND e.code <> 'two'
        GROUP BY 1, 2
        ORDER BY sum(ec.count) DESC
        LIMIT %s
        """,
        (start, end, limit),
    ).fetchall()


def emote_rows(conn, day: str, emote_id: int) -> list[Row]:
    start, end = day_bounds(day)
    rows = conn.execute(
        """
        SELECT created_at, COALESCE(chatters, count), count, clip_id
        FROM emote_counts
        WHERE emote_id = %s AND created_at >= %s AND created_at < %s
        ORDER BY created_at
        """,
        (emote_id, start, end),
    ).fetchall()
    return [Row(t=r[0], value=r[1] or 0, count=r[2] or 0, clip_id=r[3] or NO_CLIP) for r in rows]


def tick_clips(conn, day: str) -> tuple[list[datetime], list[str]]:
    """One clip per tick: every row saved in a tick shares the tick's clip."""
    start, end = day_bounds(day)
    rows = conn.execute(
        """
        SELECT created_at, min(clip_id)
        FROM emote_counts
        WHERE created_at >= %s AND created_at < %s
        GROUP BY 1
        ORDER BY 1
        """,
        (start, end),
    ).fetchall()
    return [r[0] for r in rows], [r[1] or NO_CLIP for r in rows]


# ------------------------------------------------- reproducing the dashboard


def rolling_sums(rows: list[Row]) -> list[int]:
    """SUM(value) OVER (ORDER BY created_at RANGE BETWEEN '25s' PRECEDING AND CURRENT ROW)."""
    out, lo, running = [], 0, 0
    for hi, row in enumerate(rows):
        running += row.value
        while rows[lo].t < row.t - ROLLING_WINDOW:
            running -= rows[lo].value
            lo += 1
        out.append(running)
    # RANGE includes peers: rows with the same timestamp share the full sum
    for i in range(len(rows) - 2, -1, -1):
        if rows[i].t == rows[i + 1].t:
            out[i] = out[i + 1]
    return out


def find_peaks(rows: list[Row], limit: int) -> list[tuple[datetime, int]]:
    """Greedy non-maximum suppression, as in suppressNearbyPeaks."""
    sums = rolling_sums(rows)
    order = sorted(range(len(rows)), key=lambda i: (sums[i], rows[i].t), reverse=True)
    kept: list[tuple[datetime, int]] = []
    for i in order:
        if len(kept) >= limit:
            break
        if all(abs(rows[i].t - k[0]) > NMS_WINDOW for k in kept):
            kept.append((rows[i].t, sums[i]))
    return kept


def window(rows: list[Row], times: list[datetime], lo: datetime, hi: datetime) -> list[Row]:
    return rows[bisect_left(times, lo) : bisect_right(times, hi)]


def pick_clip_row(rows: list[Row], times: list[datetime], peak: datetime) -> Row | None:
    """The clip query: prefer rows with a clip, then the busiest."""
    candidates = window(rows, times, peak - CLIP_PICK_BEFORE, peak + CLIP_PICK_AFTER)
    if not candidates:
        return None
    return min(candidates, key=lambda r: (r.clip_id == NO_CLIP, -r.value, r.t))


def burst_onset(rows: list[Row], times: list[datetime], busiest: Row) -> tuple[Row, float]:
    before = window(rows, times, busiest.t - timedelta(minutes=5), busiest.t - timedelta(minutes=1))
    baseline = statistics.median([r.value for r in before]) if before else 0.0
    threshold = baseline + ONSET_FRACTION * max(busiest.value - baseline, 0)
    i = bisect_left(times, busiest.t)
    onset = busiest
    while i - 1 >= 0 and rows[i - 1].t >= busiest.t - ONSET_LOOKBACK and rows[i - 1].value > threshold:
        i -= 1
        onset = rows[i]
    return onset, baseline


def minute_series(rows: list[Row]) -> tuple[list[datetime], list[float]]:
    buckets: dict[datetime, int] = defaultdict(int)
    for r in rows:
        buckets[r.t.replace(second=0, microsecond=0)] += r.count
    keys = sorted(buckets)
    return keys, [float(buckets[k]) for k in keys]


def trailing_average(values: list[float], preceding: int) -> list[float]:
    """AVG(sum) OVER (ORDER BY bucket ROWS BETWEEN n PRECEDING AND CURRENT ROW)."""
    out = []
    for i in range(len(values)):
        chunk = values[max(0, i - preceding) : i + 1]
        out.append(sum(chunk) / len(chunk))
    return out


def visible_peak(minutes: list[datetime], values: list[float], around: datetime) -> datetime | None:
    """Where the hump for this spike tops out on the chart: the highest point
    from a couple of minutes before the real peak to well after it."""
    lo = bisect_left(minutes, around - timedelta(minutes=2))
    hi = bisect_right(minutes, around + timedelta(minutes=8))
    if lo >= hi:
        return None
    best = max(range(lo, hi), key=lambda i: (values[i], -i))
    return minutes[best]


def nearest_clip(tick_times: list[datetime], tick_ids: list[str], clicked: datetime) -> tuple[datetime | None, str | None]:
    """selectNearestClip: a tick 8-23s after the clicked time that has a clip."""
    lo = bisect_left(tick_times, clicked + NEAREST_CLIP_MIN)
    hi = bisect_right(tick_times, clicked + NEAREST_CLIP_MAX)
    for i in range(lo, hi):
        if tick_ids[i] != NO_CLIP:
            return tick_times[i], tick_ids[i]
    return None, None


def collect(conn, days: int, emotes_per_stream: int, peaks_per_emote: int) -> tuple[list[Peak], dict]:
    peaks: list[Peak] = []
    tick_stats = {"ticks": 0, "ticks_with_clip": 0, "per_day": [], "edges": []}
    stream_list = stream_days(conn, days)
    print(f"{len(stream_list)} stream days in the last {days} days", file=sys.stderr)
    for day in stream_list:
        tick_times, tick_ids = tick_clips(conn, day)
        with_clip = sum(1 for c in tick_ids if c != NO_CLIP)
        tick_stats["ticks"] += len(tick_ids)
        tick_stats["ticks_with_clip"] += with_clip
        tick_stats["per_day"].append((day, len(tick_ids), with_clip))
        # the last clips before the stream ended: if a clip holds footage from
        # after the call, these come out shorter than the rest
        clip_ticks = [(t, c) for t, c in zip(tick_times, tick_ids) if c != NO_CLIP]
        if clip_ticks:
            tick_stats["edges"].append({"day": day, "last_clip_tick": clip_ticks[-1][0], "ticks": clip_ticks[-EDGE_TICKS:]})

        for emote_rank, (emote_id, code) in enumerate(top_emotes(conn, day, emotes_per_stream), start=1):
            rows = emote_rows(conn, day, emote_id)
            if not rows:
                continue
            times = [r.t for r in rows]
            minutes, minute_values = minute_series(rows)
            smooth5 = trailing_average(minute_values, HISTORICAL_ROLLING_AVERAGE)
            smooth2 = trailing_average(minute_values, LIVE_ROLLING_AVERAGE)

            for peak_rank, (peak_time, rolling_sum) in enumerate(find_peaks(rows, peaks_per_emote), start=1):
                in_window = window(rows, times, peak_time - CLIP_PICK_BEFORE, peak_time + CLIP_PICK_AFTER)
                busiest = max(in_window, key=lambda r: (r.value, -r.t.timestamp()))
                onset, baseline = burst_onset(rows, times, busiest)
                series = [(r.t, r.value) for r in window(rows, times, busiest.t - timedelta(seconds=70), busiest.t + timedelta(seconds=40))]
                chosen = pick_clip_row(rows, times, peak_time)
                p = Peak(
                    day=day,
                    emote=code,
                    emote_rank=emote_rank,
                    peak_rank=peak_rank,
                    peak_time=peak_time,
                    rolling_sum=rolling_sum,
                    busiest_row=busiest.t,
                    onset_row=onset.t,
                    baseline=baseline,
                    series=series,
                )
                if chosen and chosen.clip_id != NO_CLIP:
                    p.chosen_row, p.chosen_clip = chosen.t, chosen.clip_id

                p.raw_peak_minute = visible_peak(minutes, minute_values, busiest.t)
                p.smooth5_peak_minute = visible_peak(minutes, smooth5, busiest.t)
                p.smooth2_peak_minute = visible_peak(minutes, smooth2, busiest.t)
                if p.raw_peak_minute:
                    p.click_raw_row, p.click_raw_clip = nearest_clip(tick_times, tick_ids, p.raw_peak_minute)
                if p.smooth5_peak_minute:
                    p.click_smooth5_row, p.click_smooth5_clip = nearest_clip(tick_times, tick_ids, p.smooth5_peak_minute)

                lo = bisect_left(tick_times, busiest.t - NEIGHBOURS_BEFORE)
                hi = bisect_right(tick_times, busiest.t + NEIGHBOURS_AFTER)
                p.neighbours = [(tick_times[i], tick_ids[i]) for i in range(lo, hi) if tick_ids[i] != NO_CLIP]
                peaks.append(p)
        print(f"  {day}: {len(tick_ids)} ticks, {with_clip} with a clip", file=sys.stderr)
    return peaks, tick_stats


# ------------------------------------------------------------------- twitch


def parse_ts(s: str) -> datetime:
    return datetime.fromisoformat(s.replace("Z", "+00:00"))


def twitch_geometry(clip_ids: set[str], client_id: str, client_secret: str) -> tuple[dict[str, ClipGeom], dict, dict[str, float]]:
    """Absolute footage span of each clip: the VOD's start + vod_offset.
    Also returns every found clip's duration."""
    stats = {"asked": len(clip_ids), "found": 0, "with_vod_offset": 0}
    with httpx.Client(timeout=30) as http:
        token = http.post(
            "https://id.twitch.tv/oauth2/token",
            data={"client_id": client_id, "client_secret": client_secret, "grant_type": "client_credentials"},
        ).raise_for_status().json()["access_token"]
        headers = {"Client-Id": client_id, "Authorization": f"Bearer {token}"}

        def get(path: str, ids: list[str]) -> list[dict]:
            out = []
            for i in range(0, len(ids), 100):
                params = [("id", x) for x in ids[i : i + 100]]
                resp = http.get(f"https://api.twitch.tv/helix/{path}", params=params, headers=headers)
                resp.raise_for_status()
                out.extend(resp.json()["data"])
            return out

        clips = get("clips", sorted(clip_ids))
        stats["found"] = len(clips)
        video_ids = sorted({c["video_id"] for c in clips if c.get("video_id")})
        videos = {v["id"]: v for v in get("videos", video_ids)} if video_ids else {}
        stats["with_video_id"] = sum(1 for c in clips if c.get("video_id"))
        stats["with_raw_vod_offset"] = sum(1 for c in clips if c.get("vod_offset") is not None)
        stats["videos_found"] = f"{len(videos)}/{len(video_ids)}"
        for c in sorted(clips, key=lambda c: c["created_at"])[-2:]:
            sample = {k: c.get(k) for k in ("id", "video_id", "vod_offset", "created_at", "duration", "creator_name")}
            print(f"sample clip: {sample}", file=sys.stderr)
        print(f"twitch stats: {stats}", file=sys.stderr)

    geoms: dict[str, ClipGeom] = {}
    for c in clips:
        video = videos.get(c.get("video_id") or "")
        if c.get("vod_offset") is None or not video:
            continue
        video_start = parse_ts(video["created_at"])
        start = video_start + timedelta(seconds=c["vod_offset"])
        geoms[c["id"]] = ClipGeom(
            start=start,
            end=start + timedelta(seconds=float(c["duration"])),
            twitch_created=parse_ts(c["created_at"]),
            video_id=video["id"],
            video_start=video_start,
        )
    stats["with_vod_offset"] = len(geoms)
    return geoms, stats, {c["id"]: float(c["duration"]) for c in clips}


# ------------------------------------------------------------------ report


def pct(n: int, d: int) -> str:
    return f"{100 * n / d:.0f}% ({n}/{d})" if d else "n/a"


def quantiles(values: list[float]) -> str:
    if not values:
        return "n/a"
    values = sorted(values)
    q = lambda f: values[min(len(values) - 1, int(f * len(values)))]
    return f"p10 {q(0.1):+.0f} · median {statistics.median(values):+.0f} · p90 {q(0.9):+.0f}"


def covers(g: ClipGeom, p: Peak, lag: float, setup: float) -> bool:
    end = p.trigger_end(lag)
    return g.start <= end - timedelta(seconds=setup) and end <= g.end


def report(peaks: list[Peak], tick_stats: dict, geoms: dict[str, ClipGeom] | None, twitch_stats: dict | None,
           durations: dict[str, float] | None, args) -> str:
    out: list[str] = []
    w = out.append
    dash = [p for p in peaks if p.peak_rank == 1]
    days = sorted({p.day for p in peaks})
    w("# Clip coverage report\n")
    w(f"{len(days)} stream days ({days[0] if days else '-'} to {days[-1] if days else '-'}), "
      f"top {args.emotes_per_stream} emotes per stream, top {args.peaks_per_emote} peaks per emote: "
      f"{len(peaks)} peaks. \"Dashboard spikes\" are rank-1 peaks, the ⚡ markers on the stream page.\n")

    # ---- check 1
    w("## 1. Availability: does a peak get a clip at all?\n")
    w(f"- Ticks with a clip: {pct(tick_stats['ticks_with_clip'], tick_stats['ticks'])}")
    w(f"- Dashboard spikes with a clip: {pct(sum(1 for p in dash if p.chosen_clip), len(dash))} (spikes without one are hidden)")
    w(f"- All peaks with a clip: {pct(sum(1 for p in peaks if p.chosen_clip), len(peaks))}")
    bad_days = [(d, n, c) for d, n, c in tick_stats["per_day"] if n and c / n < 0.9]
    if bad_days:
        w(f"- Days where under 90% of ticks got a clip: " + ", ".join(f"{d} ({100*c/n:.0f}%)" for d, n, c in bad_days))
    w("")

    # ---- check 2
    w("## 2. Chart lag: where the hump peaks vs where chat peaked\n")
    w("Seconds from the busiest 10s row to the top of that emote's line on the chart "
      "(minute buckets; Highcharts plots a bucket at its start).\n")
    for label, attr in [("Past stream (5-row trailing average)", "smooth5_peak_minute"),
                        ("Live (2-row trailing average)", "smooth2_peak_minute"),
                        ("No smoothing", "raw_peak_minute")]:
        lags = [(getattr(p, attr) - p.busiest_row).total_seconds() for p in dash if getattr(p, attr)]
        w(f"- {label}: {quantiles(lags)}")
    w("")
    w("The ⚡ marker sits at the chosen clip's row, so on a past stream it lands this far left of its hump.\n")

    # ---- check 3
    w("## 3. Coverage: does the clip's footage contain the trigger?\n")
    if geoms is None:
        w("Skipped: set TWITCH_CLIENT_ID and TWITCH_CLIENT_SECRET to run it.\n")
        return "\n".join(out)
    w(f"Twitch returned {twitch_stats['found']} of {twitch_stats['asked']} clips; "
      f"{twitch_stats['with_vod_offset']} still have a VOD to place them (VODs expire, so older streams drop out). "
      f"Clips with a video_id: {twitch_stats.get('with_video_id')}, with a vod_offset: {twitch_stats.get('with_raw_vod_offset')}, "
      f"videos found: {twitch_stats.get('videos_found')}.\n")

    w("### Stream end probe\n")
    w(f"Clip durations (all found clips): {quantiles(list(durations.values()))} s. "
      "The last clips before each stream ended, by how long before the stream's last clip they were made. "
      "A clip that holds footage from after its API call is cut short when the stream ends within that time.\n")
    w("| ticks before last clip | seconds before | median duration | min duration | streams |")
    w("|---|---|---|---|---|")
    for k in range(EDGE_TICKS - 1, -1, -1):
        durs, secs = [], []
        for e in tick_stats["edges"]:
            if len(e["ticks"]) > k:
                t, cid = e["ticks"][-1 - k]
                if cid in durations:
                    durs.append(durations[cid])
                    secs.append((e["last_clip_tick"] - t).total_seconds())
        if durs:
            w(f"| {k} | {statistics.median(secs):.0f} | {statistics.median(durs):.1f} | {min(durs):.1f} | {len(durs)} |")
    w("")
    w(f"- Burst onset to busiest row: {quantiles([(p.busiest_row - p.onset_row).total_seconds() for p in peaks])} s")
    w(f"- Busiest row to the chosen clip's row: "
      f"{quantiles([(p.chosen_row - p.busiest_row).total_seconds() for p in peaks if p.chosen_row])} s")
    w("")
    if geoms:
        geometry_section(w, peaks, geoms)
        coverage_sections(w, peaks, geoms, "Measured from VODs")
        spot_checks(w, peaks, geoms, vod=True)
    else:
        w("No clip has a VOD, so a clip's footage can't be placed on the stream's timeline directly. "
          "The sections below assume each clip holds a fixed window around the moment it was made "
          "(its row time), under each of two models.\n")
        for label, before, after in GEOMETRY_MODELS:
            coverage_sections(w, peaks, modeled_geoms(peaks, before, after), label)
        label, before, after = GEOMETRY_MODELS[0]
        spot_checks(w, peaks, modeled_geoms(peaks, before, after), vod=False)
    return "\n".join(out)


GEOMETRY_MODELS = [
    ("Model A: the 30s before the API call (the code's comment; fits the stream end probe)", -30, 0),
    ("Model B: 25s before to 5s after the call (Twitch's docs)", -25, 5),
]


def modeled_geoms(peaks: list[Peak], before: float, after: float) -> dict[str, ClipGeom]:
    rows: dict[str, datetime] = {}
    for p in peaks:
        for t, cid in p.neighbours:
            rows[cid] = t
        for t, cid in ((p.chosen_row, p.chosen_clip), (p.click_raw_row, p.click_raw_clip),
                       (p.click_smooth5_row, p.click_smooth5_clip)):
            if t and cid:
                rows[cid] = t
    return {cid: ClipGeom(start=t + timedelta(seconds=before), end=t + timedelta(seconds=after),
                          twitch_created=t, video_id="", video_start=t) for cid, t in rows.items()}


def geometry_section(w, peaks: list[Peak], geoms: dict[str, ClipGeom]) -> None:
    rel_start, rel_end, durations, created_vs_row = [], [], [], []
    for p in peaks:
        for t, cid in p.neighbours:
            g = geoms.get(cid)
            if g:
                rel_start.append((g.start - t).total_seconds())
                rel_end.append((g.end - t).total_seconds())
                durations.append((g.end - g.start).total_seconds())
                created_vs_row.append((g.twitch_created - t).total_seconds())
    w("### What footage a clip holds, relative to the row it was saved with\n")
    w(f"- clip start: {quantiles(rel_start)} s")
    w(f"- clip end: {quantiles(rel_end)} s")
    w(f"- duration: {quantiles(durations)} s")
    w(f"- Twitch's clip created_at minus our row time: {quantiles(created_vs_row)} s")
    w("")


def coverage_sections(w, peaks: list[Peak], geoms: dict[str, ClipGeom], label: str) -> None:
    dash = [p for p in peaks if p.peak_rank == 1]
    placed = [p for p in peaks if p.chosen_clip and p.chosen_clip in geoms]
    placed_dash = [p for p in placed if p.peak_rank == 1]
    w(f"### {label}\n")
    pos = [(p.trigger_end(DEFAULT_LAG) - geoms[p.chosen_clip].start).total_seconds() for p in placed]
    w(f"Trigger end, seconds into the chosen 30s clip (lag {DEFAULT_LAG:.0f}s): {quantiles(pos)}. "
      f"Everything before that point in the clip is setup.\n")
    w("Share of peaks whose chosen clip spans [trigger end - setup, trigger end]:\n")
    w("| lag \\ setup | " + " | ".join(f"{s:.0f}s" for s in SETUP_SWEEP) + " |")
    w("|---|" + "---|" * len(SETUP_SWEEP))
    for lag in LAG_SWEEP:
        cells = [pct(sum(covers(geoms[p.chosen_clip], p, lag, s) for p in placed), len(placed)) for s in SETUP_SWEEP]
        w(f"| {lag:.0f}s | " + " | ".join(cells) + " |")
    w("")
    for setup in (0.0, 10.0):
        w(f"- Dashboard spikes only, setup {setup:.0f}s, lag {DEFAULT_LAG:.0f}s: "
          f"{pct(sum(covers(geoms[p.chosen_clip], p, DEFAULT_LAG, setup) for p in placed_dash), len(placed_dash))}")
    for name, clip_attr in [("Clicking the top of the hump on a past stream", "click_smooth5_clip"),
                            ("Clicking the peak with no smoothing", "click_raw_clip")]:
        hits = [p for p in dash if getattr(p, clip_attr) in geoms]
        w(f"- {name}: trigger in clip {pct(sum(covers(geoms[getattr(p, clip_attr)], p, DEFAULT_LAG, 0) for p in hits), len(hits))}, "
          f"with 10s of setup {pct(sum(covers(geoms[getattr(p, clip_attr)], p, DEFAULT_LAG, 10) for p in hits), len(hits))}")
    w("")
    w(f"If we took the clip from N ticks after a reference row instead (lag {DEFAULT_LAG:.0f}s):\n")
    w("| rule | setup 0s | setup 10s | setup 20s |")
    w("|---|---|---|---|")
    for ref_name, ref in [("busiest row", "busiest_row"), ("onset row", "onset_row")]:
        for k in range(-1, 4):
            cells = []
            for setup in SETUP_SWEEP:
                hit = total = 0
                for p in peaks:
                    target = getattr(p, ref) + k * TICK
                    match = min(p.neighbours, key=lambda n: abs(n[0] - target), default=None)
                    if not match or abs(match[0] - target) > timedelta(seconds=5) or match[1] not in geoms:
                        continue
                    total += 1
                    hit += covers(geoms[match[1]], p, DEFAULT_LAG, setup)
                cells.append(pct(hit, total))
            w(f"| {ref_name} {k:+d} | " + " | ".join(cells) + " |")
    w("")


def spot_checks(w, peaks: list[Peak], geoms: dict[str, ClipGeom], vod: bool) -> None:
    placed_dash = [p for p in peaks if p.peak_rank == 1 and p.chosen_clip in geoms]
    w("### Spot checks\n")
    if vod:
        w("Chosen clips that miss the punchline, then a few hits. The VOD link opens 20s before the estimated trigger.\n")
        misses = [p for p in placed_dash if not covers(geoms[p.chosen_clip], p, DEFAULT_LAG, 0)]
        hits = [p for p in placed_dash if covers(geoms[p.chosen_clip], p, DEFAULT_LAG, 0)]
        for label, sample in (("miss", misses[:12]), ("hit", hits[:6])):
            for p in sample:
                g = geoms[p.chosen_clip]
                vod_t = max(0, int((p.trigger_end(DEFAULT_LAG) - g.video_start).total_seconds()) - 20)
                into = (p.trigger_end(DEFAULT_LAG) - g.start).total_seconds()
                w(f"- {label}: {p.day} {p.emote} (trigger {into:+.0f}s into clip) "
                  f"clip https://clips.twitch.tv/{p.chosen_clip} · "
                  f"VOD https://www.twitch.tv/videos/{g.video_id}?t={vod_t // 3600}h{vod_t % 3600 // 60}m{vod_t % 60}s")
    else:
        w("The latest dashboard spikes. Watch each clip and note where the moment chat reacted to lands; "
          "under model A the estimate says it ends about this many seconds in.\n")
        for p in sorted(placed_dash, key=lambda p: p.busiest_row, reverse=True)[:16]:
            into = (p.trigger_end(DEFAULT_LAG) - geoms[p.chosen_clip].start).total_seconds()
            w(f"- {p.day} {p.emote}: trigger ends ~{into:.0f}s into https://clips.twitch.tv/{p.chosen_clip} "
              f"(reaction ramp {(p.busiest_row - p.onset_row).total_seconds():.0f}s)")
    w("")


def write_csv(peaks: list[Peak], geoms: dict[str, ClipGeom] | None, path: Path) -> None:
    fields = [f for f in Peak.__dataclass_fields__ if f not in ("neighbours", "series")]
    with path.open("w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(fields + ["clip_start", "clip_end", "trigger_end_lag5", "covers_lag5_setup0", "covers_lag5_setup10"])
        for p in peaks:
            d = asdict(p)
            g = geoms.get(p.chosen_clip) if geoms and p.chosen_clip else None
            writer.writerow(
                [d[k] for k in fields]
                + [g.start if g else "", g.end if g else "", p.trigger_end(DEFAULT_LAG),
                   covers(g, p, DEFAULT_LAG, 0) if g else "", covers(g, p, DEFAULT_LAG, 10) if g else ""]
            )


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--days", type=int, default=45)
    parser.add_argument("--emotes-per-stream", type=int, default=DASHBOARD_SPIKE_EMOTES)
    parser.add_argument("--peaks-per-emote", type=int, default=3)
    parser.add_argument("--out", type=Path, default=Path("clip_coverage_out"))
    parser.add_argument("--skip-twitch", action="store_true")
    args = parser.parse_args()

    dsn = os.environ.get("DATABASE_URL")
    if not dsn:
        sys.exit("DATABASE_URL is required")
    with psycopg.connect(dsn) as conn:
        conn.read_only = True
        print(f"database host {conn.info.host}:{conn.info.port}", file=sys.stderr)
        peaks, tick_stats = collect(conn, args.days, args.emotes_per_stream, args.peaks_per_emote)

    geoms = twitch_stats = durations = None
    # CLIENT_ID / CLIENT_SECRET are the bot service's own variable names
    client_id = os.environ.get("TWITCH_CLIENT_ID") or os.environ.get("CLIENT_ID")
    client_secret = os.environ.get("TWITCH_CLIENT_SECRET") or os.environ.get("CLIENT_SECRET")
    if not args.skip_twitch and client_id and client_secret:
        ids = {p.chosen_clip for p in peaks if p.chosen_clip}
        ids |= {p.click_smooth5_clip for p in peaks if p.click_smooth5_clip}
        ids |= {p.click_raw_clip for p in peaks if p.click_raw_clip}
        ids |= {cid for p in peaks for _, cid in p.neighbours}
        ids |= {cid for e in tick_stats["edges"] for _, cid in e["ticks"]}
        print(f"looking up {len(ids)} clips on Twitch", file=sys.stderr)
        geoms, twitch_stats, durations = twitch_geometry(ids, client_id, client_secret)

    args.out.mkdir(parents=True, exist_ok=True)
    text = report(peaks, tick_stats, geoms, twitch_stats, durations, args)
    (args.out / "report.md").write_text(text)
    write_csv(peaks, geoms, args.out / "peaks.csv")
    print(text)


if __name__ == "__main__":
    main()
