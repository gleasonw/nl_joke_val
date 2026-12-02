import { ClipThumb } from "@/components/ClipThumb";
import { TwitchClip } from "@/components/TwitchClip";
import { useTopClipHero } from "@/hooks";
import { EmoteClipResponse, TopClip } from "@/types";
import {
  clipScoreExplanation,
  formatCompact,
  formatScoreShort,
  retiredEmoteCodes,
} from "@/utils";
import { createFileRoute, Link } from "@tanstack/react-router";
import clsx from "clsx";
import React, { useMemo } from "react";
import { z } from "zod";

const spans = ["9 hours", "1 week", "1 month", "1 year", "all"] as const;

const allTimeSearchParams = z.object({
  span: z.enum(spans).default("all").optional(),
  retired: z.boolean().optional(),
});

export const Route = createFileRoute("/all-time")({
  component: TrophyCase,
  validateSearch: allTimeSearchParams,
});

const spanToLabel = new Map<string, string>([
  ["9 hours", "Last stream"],
  ["1 week", "Week"],
  ["1 month", "Month"],
  ["1 year", "Year"],
  ["all", "All time"],
]);

const medals = {
  1: { color: "hsl(var(--gold))", label: "1st", height: "h-12" },
  2: { color: "#C9CED8", label: "2nd", height: "h-8" },
  3: { color: "#D08A5A", label: "3rd", height: "h-5" },
} as const;

function clipDate(clip: TopClip) {
  return new Date(clip.Clip.CreatedAt).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    year: "numeric",
  });
}

function TrophyCase() {
  const { span = "all", retired = false } = Route.useSearch();
  const { data: heroClips, isLoading } = useTopClipHero({ span });

  const emotes = useMemo(
    () =>
      (heroClips ?? [])
        .filter((e) => retired || !retiredEmoteCodes.has(e.code))
        .filter((e) => e.clips.length > 0)
        .sort((a, b) => b.sum - a.sum),
    [heroClips, retired],
  );

  const hasRetired = heroClips?.some((e) => retiredEmoteCodes.has(e.code));

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-end gap-5">
        <div className="flex flex-col gap-1.5">
          <span className="text-[13px] font-semibold uppercase tracking-[0.14em] text-gold">
            Hall of fame
          </span>
          <h1 className="text-4xl font-bold tracking-tight">
            The trophy case
          </h1>
          <p className="max-w-xl text-[15px] text-muted-foreground">
            The hardest chat reactions for every emote, scored against how busy
            chat normally was that stream.
          </p>
        </div>
        <div
          role="group"
          aria-label="Time span"
          className="ml-auto flex flex-wrap gap-1 rounded-xl bg-card p-1"
        >
          {spans.map((s) => (
            <Link
              key={s}
              to="/all-time"
              search={(prev) => ({ ...prev, span: s })}
              className={clsx(
                "rounded-lg px-3.5 py-2.5 text-sm font-semibold",
                s === span
                  ? "bg-gold text-background"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              {spanToLabel.get(s)}
            </Link>
          ))}
        </div>
      </div>

      {isLoading ? (
        <div className="h-40 animate-pulse rounded-2xl bg-card" />
      ) : emotes.length === 0 ? (
        <p className="rounded-2xl bg-card p-8 text-muted-foreground">
          No clips for this span yet.
        </p>
      ) : (
        <>
          <ChampionBanner emotes={emotes} span={span} />
          <section
            aria-label="Trophies by emote"
            className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3"
          >
            {emotes.map((e, i) => (
              <EmoteTrophies key={e.emote_id} emote={e} rank={i + 1} />
            ))}
          </section>
        </>
      )}

      {hasRetired ? (
        <p className="text-sm text-muted-foreground">
          lul_kekw_icant and pog_pogcrazy_letsgo are old tracking stocks for
          grouped emotes, from before each emote was counted separately.{" "}
          <Link
            to="/all-time"
            search={(prev) => ({ ...prev, retired: !retired })}
            className="text-gold underline"
          >
            {retired ? "Hide them" : "Show them"}
          </Link>
        </p>
      ) : null}
    </div>
  );
}

function ChampionBanner({
  emotes,
  span,
}: {
  emotes: EmoteClipResponse[];
  span: string;
}) {
  const [playing, setPlaying] = React.useState(false);
  const champion = emotes[0];
  const candidates = emotes.flatMap((e) =>
    e.clips.map((clip) => ({ clip, emote: e })),
  );
  const greatest = candidates.reduce<(typeof candidates)[number] | undefined>(
    (best, c) => (!best || c.clip.Score > best.clip.Score ? c : best),
    undefined,
  );
  if (!champion || !greatest) {
    return null;
  }

  const total = emotes.reduce((sum, e) => sum + e.sum, 0);
  const share = total ? Math.round((champion.sum / total) * 100) : 0;

  return (
    <section
      aria-label="Champion"
      className="flex flex-col gap-4 rounded-2xl bg-card p-6"
    >
      <div className="flex flex-wrap items-center gap-6">
        <img
          src={champion.emote_url}
          alt={champion.code}
          className="h-24 w-24 object-contain"
        />
        <div className="flex min-w-[240px] flex-1 flex-col gap-1">
          <span className="text-[13px] font-semibold uppercase tracking-[0.12em] text-gold">
            Champion · {spanToLabel.get(span)?.toLowerCase()}
          </span>
          <span className="text-3xl font-bold">{champion.code}</span>
          <span className="text-[15px] text-muted-foreground">
            {formatCompact(champion.sum)} uses · {share}% of the top{" "}
            {emotes.length}
          </span>
        </div>
        <button
          onClick={() => setPlaying((p) => !p)}
          className="flex min-w-[300px] flex-1 items-center gap-4 rounded-xl bg-background p-3 text-left"
          title={clipScoreExplanation}
        >
          <ClipThumb
            clipId={greatest.clip.ClipID}
            thumbnail={greatest.clip.Clip.Thumbnail}
            className="w-40 shrink-0"
          />
          <span className="flex flex-col gap-1">
            <span className="flex items-center gap-2 text-xs text-muted-foreground">
              <img
                src={greatest.emote.emote_url}
                alt=""
                className="h-5 w-5 object-contain"
              />
              Greatest {greatest.emote.code} moment
            </span>
            <span className="text-2xl font-bold text-gold">
              {formatScoreShort(greatest.clip.Score) ?? greatest.clip.Count}{" "}
              <span className="text-base font-semibold">normal chat</span>
            </span>
            <span className="text-[13px] text-muted-foreground">
              {clipDate(greatest.clip)} · {greatest.clip.Count} reactions
            </span>
          </span>
        </button>
      </div>
      {playing ? <TwitchClip clip_id={greatest.clip.ClipID} /> : null}
    </section>
  );
}

function EmoteTrophies({
  emote,
  rank,
}: {
  emote: EmoteClipResponse;
  rank: number;
}) {
  const [playing, setPlaying] = React.useState<string | null>(null);
  const [expanded, setExpanded] = React.useState(false);

  const clips = emote.clips.slice().sort((a, b) => a.Rank - b.Rank);
  // podium order: 2nd, 1st, 3rd
  const places = [2, 1, 3] as const;
  const podium = places.flatMap((place) => {
    const clip = clips[place - 1];
    return clip ? [{ clip, place }] : [];
  });
  const rest = clips.slice(3);

  return (
    <article
      className="flex flex-col gap-3.5 rounded-2xl bg-card p-4"
      data-id={emote.emote_id}
    >
      <div className="flex items-center gap-3">
        <span className="w-6 font-mono text-sm text-muted-foreground">
          {rank}
        </span>
        <img src={emote.emote_url} alt="" className="h-11 w-11 object-contain" />
        <div className="flex flex-col">
          <span className="text-lg font-bold">{emote.code}</span>
          <span className="text-xs text-muted-foreground">
            {formatCompact(emote.sum)} uses
          </span>
        </div>
        {rest.length > 0 ? (
          <button
            onClick={() => setExpanded((x) => !x)}
            className="ml-auto px-1 py-3 text-[13px] text-gold"
            aria-expanded={expanded}
          >
            {expanded ? "Top 3 only" : `All ${clips.length} →`}
          </button>
        ) : null}
      </div>

      <div className="grid grid-cols-3 items-end gap-2">
        {podium.map(({ clip, place }) => (
          <button
            key={clip.ClipID}
            onClick={() =>
              setPlaying((p) => (p === clip.ClipID ? null : clip.ClipID))
            }
            className="flex flex-col gap-1.5 text-left"
            title={`${medals[place].label}: ${clipDate(clip)} · ${clip.Count} reactions`}
          >
            <ClipThumb
              clipId={clip.ClipID}
              thumbnail={clip.Clip.Thumbnail}
              className={clsx(playing === clip.ClipID && "opacity-60")}
            >
              <span
                className="absolute inset-0 rounded-lg outline outline-2 -outline-offset-2"
                style={{ outlineColor: medals[place].color }}
              />
            </ClipThumb>
            <span
              className="text-[15px] font-bold"
              style={{ color: medals[place].color }}
            >
              {formatScoreShort(clip.Score) ?? clip.Count}
            </span>
            <span
              className={clsx(
                "flex justify-center rounded-t-md pt-1 text-xs font-bold text-background",
                medals[place].height,
              )}
              style={{ background: medals[place].color }}
            >
              {medals[place].label}
            </span>
          </button>
        ))}
      </div>

      {expanded ? (
        <ol className="flex flex-col" start={4}>
          {rest.map((clip) => (
            <li key={clip.ClipID}>
              <button
                onClick={() =>
                  setPlaying((p) => (p === clip.ClipID ? null : clip.ClipID))
                }
                className="flex w-full items-center gap-3 border-t border-border py-2.5 text-left text-sm"
              >
                <span className="w-6 font-mono text-muted-foreground">
                  {clip.Rank}
                </span>
                <span className="font-semibold">
                  {formatScoreShort(clip.Score) ?? clip.Count}
                </span>
                <span className="ml-auto text-muted-foreground">
                  {clipDate(clip)}
                </span>
              </button>
            </li>
          ))}
        </ol>
      ) : null}

      {playing ? <TwitchClip clip_id={playing} /> : null}
    </article>
  );
}
