import { createLazyFileRoute, Link, useNavigate } from "@tanstack/react-router";
import {
  useDashboardState,
  useLiveStatus,
  useNextStreamDate,
  usePreviousStreamDate,
  useSeriesPicker,
  useSeriesState,
} from "../hooks";
import React, { useMemo } from "react";
import { keepPreviousData, useQueries, useQuery } from "@tanstack/react-query";
import Highcharts from "highcharts";
import HighchartsReact from "highcharts-react-official";
import { ArrowLeft, ArrowRight, X } from "lucide-react";
import clsx from "clsx";
import { getClips, getEmoteSums, getLatestEmoteSums, getLatestSeries, getSeries } from "@/api";
import { ClipAtTime } from "@/components/ClipAtTime";
import { ClipThumb } from "@/components/ClipThumb";
import { DatePicker } from "@/components/DatePicker";
import { EmoteInput } from "@/components/EmoteInput";
import {
  HistoricalMinusTwoClip,
  HistoricalPlusTwoClip,
} from "@/components/HistoricalClipHeroes";
import { Clip, EmoteSum, TimeSeries } from "@/types";
import { clipScoreExplanation, DashboardURLState, formatScoreShort } from "@/utils";

export const Route = createLazyFileRoute("/")({
  component: ControlRoom,
});

type LiveSpan = "30 minutes" | "1 hour" | "9 hours";
const liveSpans: { span: LiveSpan; label: string }[] = [
  { span: "30 minutes", label: "30m" },
  { span: "1 hour", label: "1h" },
  { span: "9 hours", label: "Whole stream" },
];

const SPIKE_EMOTES = 4;
const LIVE_REFRESH = 10_000;

type Spike = { clip: Clip; emote: EmoteSum };

function formatClock(d: Date) {
  return d.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
}

function formatDuration(ms: number) {
  const mins = Math.round(ms / 60_000);
  const h = Math.floor(mins / 60);
  return h ? `${h}h ${mins % 60}m` : `${mins}m`;
}

function ControlRoom() {
  const { data: isNlLive } = useLiveStatus();
  const { from, seriesParams } = useDashboardState();
  const isLive = Boolean(isNlLive) && !from;
  const liveSpan: LiveSpan =
    (seriesParams?.span as LiveSpan | undefined) &&
    liveSpans.some((s) => s.span === seriesParams?.span)
      ? (seriesParams?.span as LiveSpan)
      : "30 minutes";

  // the emotes that ruled this window
  const { data: sums } = useQuery({
    queryKey: ["controlRoomSums", isLive, liveSpan, from],
    queryFn: () =>
      isLive
        ? getLatestEmoteSums({ span: liveSpan, limit: 8 })
        : getEmoteSums({ from, limit: 8 }),
    refetchInterval: isLive ? LIVE_REFRESH : false,
    placeholderData: keepPreviousData,
  });
  const topEmotes = useMemo(() => sums?.Emotes ?? [], [sums]);

  const plotted = useSeriesPicker(topEmotes.slice(0, 5));
  const plottedIds = plotted.map((e) => e.ID);

  const { data: series, isLoading: seriesLoading } = useQuery({
    queryKey: ["controlRoomSeries", isLive, liveSpan, from, plottedIds],
    queryFn: () =>
      isLive
        ? getLatestSeries({
            span: liveSpan,
            grouping: "minute",
            rollingAverage: 2,
            emote_ids: plottedIds,
          })
        : getSeries({
            from,
            span: "9 hours",
            grouping: "minute",
            rollingAverage: 5,
            emote_ids: plottedIds,
          }),
    enabled: plottedIds.length > 0,
    refetchInterval: isLive ? LIVE_REFRESH : false,
    placeholderData: keepPreviousData,
  });

  // the best moment for each of the top emotes, best first
  const spikeQueries = useQueries({
    queries: topEmotes.slice(0, SPIKE_EMOTES).map((emote) => ({
      queryKey: ["controlRoomSpike", emote.EmoteID, isLive, liveSpan, from],
      queryFn: () =>
        getClips({
          emote_id: emote.EmoteID,
          grouping: "25 seconds",
          limit: 1,
          from,
          span: isLive ? liveSpan : "9 hours",
        }),
      refetchInterval: isLive ? LIVE_REFRESH * 3 : false,
    })),
  });
  const spikes: Spike[] = spikeQueries
    .flatMap((q, i) => {
      const emote = topEmotes[i];
      if (!emote) return [];
      return (q.data ?? [])
        .filter((clip) => clip.clip_id && clip.clip_id !== "no_clip")
        .map((clip) => ({ clip, emote }));
    })
    .sort((a, b) => b.clip.score - a.clip.score);

  const noData = !seriesLoading && sums && topEmotes.length === 0;

  return (
    <div className="flex flex-col gap-5">
      <StreamBar isLive={isLive} liveSpan={liveSpan} series={series} />

      {noData ? (
        <div className="flex flex-col items-center gap-4 rounded-2xl bg-card p-10 text-muted-foreground">
          {from
            ? `No stream data for ${new Date(from).toLocaleDateString()}`
            : "No stream data yet"}
          <Link to="/" className="rounded-lg bg-secondary px-4 py-2.5 text-foreground">
            Back to the latest stream
          </Link>
        </div>
      ) : (
        <>
          <StatTiles
            topEmotes={topEmotes}
            spikes={spikes}
            isLive={isLive}
            series={series}
          />

          <div className="flex flex-wrap items-stretch gap-4">
            <section
              aria-label="Emotes over time"
              className="flex min-w-0 flex-[999_1_640px] flex-col gap-3 rounded-2xl border border-border bg-card p-4"
            >
              <div className="flex flex-wrap items-baseline gap-3">
                <h2 className="text-lg font-bold">
                  {isLive
                    ? `Last ${liveSpans.find((s) => s.span === liveSpan)?.label}`
                    : "The whole stream"}
                </h2>
                <span className="text-[13px] text-muted-foreground">
                  stacked emotes per minute · ⚡ = top spike · click to pull a clip
                </span>
              </div>
              <StackedChart
                series={series}
                plotted={plotted}
                spikes={spikes}
                isLoading={seriesLoading}
              />
              <div className="flex flex-wrap items-center gap-2">
                <PlottedLegend plotted={plotted} />
                <EmoteInput />
              </div>
            </section>

            <RightNow topEmotes={topEmotes} isLive={isLive} />
          </div>

          <NowPlaying />

          <SpikeFeed spikes={spikes} isLoading={spikeQueries.some((q) => q.isLoading)} />

          <section aria-label="Chat's verdict" className="flex flex-col gap-3">
            <div className="flex items-baseline gap-3">
              <h2 className="text-lg font-bold">Chat’s verdict</h2>
              <span className="text-[13px] text-muted-foreground">
                the most +2 and −2 moments
              </span>
            </div>
            <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
              <div className="rounded-2xl border border-border bg-card p-4">
                <HistoricalPlusTwoClip />
              </div>
              <div className="rounded-2xl border border-border bg-card p-4">
                <HistoricalMinusTwoClip />
              </div>
            </div>
          </section>
        </>
      )}
    </div>
  );
}

function StreamBar({
  isLive,
  liveSpan,
  series,
}: {
  isLive: boolean;
  liveSpan: LiveSpan;
  series?: TimeSeries[];
}) {
  const { from } = useDashboardState();
  const start = series?.[0] ? new Date(series[0].time) : null;
  const end = series?.at(-1) ? new Date(series.at(-1)!.time) : null;

  if (isLive) {
    return (
      <div className="flex flex-wrap items-center gap-3">
        <span className="text-sm text-muted-foreground">
          {start ? `Live since ${formatClock(start)}` : "Live now"}
        </span>
        <div role="group" aria-label="Window" className="ml-auto flex gap-1">
          {liveSpans.map((s) => (
            <Link
              key={s.span}
              to="/"
              search={(prev: DashboardURLState) => ({
                ...prev,
                seriesParams: { ...prev.seriesParams, span: s.span },
              })}
              className={clsx(
                "rounded-lg border border-border px-3 py-2 text-[13px]",
                s.span === liveSpan
                  ? "bg-secondary text-foreground"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              {s.label}
            </Link>
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="flex flex-wrap items-center gap-2">
      <PreviousStreamButton />
      <DatePicker />
      <NextStreamButton />
      <span className="text-sm text-muted-foreground">
        {start && end
          ? `${from ? "" : "Latest stream · "}${start.toLocaleDateString()} · ${formatClock(start)} – ${formatClock(end)}`
          : null}
      </span>
      {from ? (
        <Link to="/" className="ml-auto text-sm text-brand">
          Jump to latest →
        </Link>
      ) : null}
    </div>
  );
}

function PreviousStreamButton() {
  const { data: previous } = usePreviousStreamDate();
  if (!previous) {
    return null;
  }
  return (
    <Link
      to="/"
      search={(prev: DashboardURLState) => ({ ...prev, from: previous, clickedUnixSeconds: undefined, clipId: undefined })}
      aria-label="Previous stream"
      className="flex h-10 w-10 items-center justify-center rounded-lg border border-border hover:bg-secondary"
    >
      <ArrowLeft className="h-5 w-5" />
    </Link>
  );
}

function NextStreamButton() {
  const { from } = useDashboardState();
  const { data: next } = useNextStreamDate();
  if (!from || !next) {
    return null;
  }
  return (
    <Link
      to="/"
      search={(prev: DashboardURLState) => ({ ...prev, from: next, clickedUnixSeconds: undefined, clipId: undefined })}
      aria-label="Next stream"
      className="flex h-10 w-10 items-center justify-center rounded-lg border border-border hover:bg-secondary"
    >
      <ArrowRight className="h-5 w-5" />
    </Link>
  );
}

function StatTiles({
  topEmotes,
  spikes,
  isLive,
  series,
}: {
  topEmotes: EmoteSum[];
  spikes: Spike[];
  isLive: boolean;
  series?: TimeSeries[];
}) {
  const top = topEmotes[0];
  const total = top && top.Percent ? Math.round((top.Sum * 100) / top.Percent) : null;
  const best = spikes[0];
  const start = series?.[0] ? new Date(series[0].time).getTime() : null;
  const end = series?.at(-1) ? new Date(series.at(-1)!.time).getTime() : null;

  const tiles = [
    {
      label: isLive ? "Emotes this window" : "Emotes this stream",
      value: total ? total.toLocaleString("en-US") : "—",
      note: "all tracked emotes",
    },
    {
      label: "Top emote",
      value: top?.Code ?? "—",
      note: top ? `${Math.round(top.Percent)}% of all emotes` : "",
      img: top?.EmoteURL,
    },
    {
      label: "Best moment",
      value: best ? formatScoreShort(best.clip.score) ?? `${best.clip.count}` : "—",
      note: best
        ? `${best.emote.Code} at ${formatClock(new Date(best.clip.time))}`
        : "no spikes yet",
      title: clipScoreExplanation,
    },
    {
      label: isLive ? "On air" : "Stream length",
      value: start && end ? formatDuration(end - start) : "—",
      note: start ? `from ${formatClock(new Date(start))}` : "",
    },
  ];

  return (
    <section
      aria-label="Stream stats"
      className="grid grid-cols-2 gap-3 lg:grid-cols-4"
    >
      {tiles.map((t) => (
        <div
          key={t.label}
          title={t.title}
          className="flex flex-col gap-1 rounded-xl border border-border bg-card px-4 py-3.5"
        >
          <span className="text-xs uppercase tracking-[0.08em] text-muted-foreground">
            {t.label}
          </span>
          <span className="flex items-center gap-2 font-mono text-2xl font-semibold sm:text-[28px]">
            {t.img ? <img src={t.img} alt="" className="h-7 w-7 object-contain" /> : null}
            {t.value}
          </span>
          <span className="text-[13px] text-muted-foreground">{t.note}</span>
        </div>
      ))}
    </section>
  );
}

function StackedChart({
  series,
  plotted,
  spikes,
  isLoading,
}: {
  series?: TimeSeries[];
  plotted: { Code: string; HexColor: string }[];
  spikes: Spike[];
  isLoading: boolean;
}) {
  const navigate = useNavigate();

  const options = useMemo<Highcharts.Options>(() => {
    const pullClip = (x: number) =>
      navigate({
        to: "/",
        search: (prev: DashboardURLState) => ({
          ...prev,
          clickedUnixSeconds: x / 1000,
          clipId: undefined,
        }),
      });

    return {
      chart: {
        type: "areaspline",
        height: 320,
        zooming: { type: "x" },
        events: {
          click(e) {
            const x = (e as unknown as { xAxis?: { value: number }[] }).xAxis?.[0]?.value;
            if (x) pullClip(x);
          },
        },
      },
      title: { text: undefined },
      legend: { enabled: false },
      time: { useUTC: false },
      xAxis: {
        type: "datetime",
        crosshair: { color: "#2E333B" },
        plotLines: spikes.map((s, i) => ({
          value: new Date(s.clip.time).getTime(),
          color: "#E8EAED",
          dashStyle: "Dash",
          width: 1,
          zIndex: 5,
          label: {
            text: `⚡ ${s.emote.Code} ${formatScoreShort(s.clip.score) ?? ""}`,
            rotation: 0,
            // stagger so labels on nearby spikes don't overlap
            y: 14 + i * 16,
            x: 4,
            style: { color: "#E8EAED", fontSize: "11px", fontWeight: "600" },
          },
        })),
      },
      yAxis: { title: { text: undefined } },
      tooltip: { shared: true, valueDecimals: 0 },
      plotOptions: {
        areaspline: {
          stacking: "normal",
          lineWidth: 1,
          fillOpacity: 0.85,
          marker: { enabled: false },
          cursor: "pointer",
          point: {
            events: {
              click() {
                pullClip(this.x);
              },
            },
          },
        },
      },
      series: plotted.map((e) => ({
        type: "areaspline",
        name: e.Code,
        color: e.HexColor,
        data: (series ?? []).map((d) => [
          new Date(d.time).getTime(),
          Math.round(d.series[e.Code] ?? 0),
        ]),
      })),
    };
  }, [series, plotted, spikes, navigate]);

  if (isLoading && !series) {
    return <div className="h-[320px] animate-pulse rounded-lg bg-secondary" />;
  }
  return <HighchartsReact highcharts={Highcharts} options={options} />;
}

function PlottedLegend({
  plotted,
}: {
  plotted: { ID: number; Code: string; HexColor: string; Url: string }[];
}) {
  const [, toggle] = useSeriesState();
  return (
    <>
      {plotted.map((e) => (
        <button
          key={e.ID}
          onClick={() => toggle(e.ID)}
          title={`Toggle ${e.Code}`}
          className="inline-flex h-10 items-center gap-1.5 rounded-lg px-2 text-[13px] hover:bg-secondary"
        >
          <span className="h-2.5 w-2.5 rounded-sm" style={{ background: e.HexColor }} />
          <img src={e.Url} alt="" className="h-5 w-5 object-contain" />
          {e.Code}
        </button>
      ))}
    </>
  );
}

function RightNow({ topEmotes, isLive }: { topEmotes: EmoteSum[]; isLive: boolean }) {
  const max = topEmotes[0]?.Sum ?? 1;
  return (
    <section
      aria-label="Top emotes"
      className="flex min-w-0 flex-[1_1_300px] flex-col gap-2.5 rounded-2xl border border-border bg-card p-4"
    >
      <h2 className="text-lg font-bold">{isLive ? "Right now" : "Top emotes"}</h2>
      <span className="text-[13px] text-muted-foreground">
        {isLive ? "uses in this window" : "uses across the stream"}
      </span>
      <ol className="flex flex-col">
        {topEmotes.map((e, i) => (
          <li
            key={e.EmoteID}
            className="grid grid-cols-[22px_30px_1fr_auto] items-center gap-2.5 border-b border-border py-1.5 last:border-0"
          >
            <span className="font-mono text-[13px] text-muted-foreground">{i + 1}</span>
            <img src={e.EmoteURL} alt="" className="h-7 w-7 object-contain" />
            <span className="flex min-w-0 flex-col gap-1">
              <span className="truncate text-sm font-medium">{e.Code}</span>
              <span className="h-1 rounded bg-secondary">
                <span
                  className="block h-1 rounded"
                  style={{ width: `${(e.Sum / max) * 100}%`, background: e.HexColor }}
                />
              </span>
            </span>
            <span className="flex flex-col items-end">
              <span className="font-mono text-sm">{e.Sum.toLocaleString("en-US")}</span>
              <span className="font-mono text-xs text-muted-foreground">
                {Math.round(e.Percent)}%
              </span>
            </span>
          </li>
        ))}
      </ol>
    </section>
  );
}

function NowPlaying() {
  const { clickedUnixSeconds, clipId } = useDashboardState();
  if (!clickedUnixSeconds) {
    return null;
  }
  return (
    <section aria-label="Now playing" className="flex flex-col gap-3 rounded-2xl border border-border bg-card p-4">
      <div className="flex items-center gap-3">
        <h2 className="text-lg font-bold">Now playing</h2>
        <span className="text-[13px] text-muted-foreground">
          {clipId ? "spike at" : "nearest clip to"} {formatClock(new Date(clickedUnixSeconds * 1000))}
        </span>
        <Link
          to="/"
          search={(prev: DashboardURLState) => ({ ...prev, clickedUnixSeconds: undefined, clipId: undefined })}
          aria-label="Close player"
          className="ml-auto flex h-10 w-10 items-center justify-center rounded-lg hover:bg-secondary"
        >
          <X className="h-5 w-5" />
        </Link>
      </div>
      <div className="mx-auto w-full max-w-3xl">
        <ClipAtTime />
      </div>
    </section>
  );
}

function SpikeFeed({ spikes, isLoading }: { spikes: Spike[]; isLoading: boolean }) {
  return (
    <section aria-label="Spike feed" className="flex flex-col gap-3">
      <div className="flex items-baseline gap-3">
        <h2 className="text-lg font-bold">Spike feed</h2>
        <span className="text-[13px] text-muted-foreground">
          each top emote’s best moment, scored against this stream’s normal chat
        </span>
      </div>
      {isLoading && spikes.length === 0 ? (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {Array.from({ length: SPIKE_EMOTES }, (_, i) => (
            <div key={i} className="aspect-[4/3] animate-pulse rounded-xl bg-card" />
          ))}
        </div>
      ) : spikes.length === 0 ? (
        <p className="text-sm text-muted-foreground">No spikes yet.</p>
      ) : (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {spikes.map((s) => (
            <Link
              key={s.clip.clip_id}
              to="/"
              search={(prev: DashboardURLState) => ({
                ...prev,
                clickedUnixSeconds: new Date(s.clip.time).getTime() / 1000,
                clipId: s.clip.clip_id,
              })}
              className="flex flex-col overflow-hidden rounded-xl border border-border bg-card hover:border-muted-foreground"
              title={clipScoreExplanation}
            >
              <ClipThumb clipId={s.clip.clip_id} thumbnail={s.clip.thumbnail} className="rounded-none">
                <span className="absolute right-2 top-2 rounded-md bg-background px-2 py-1 font-mono text-[13px] font-semibold text-brand">
                  {formatScoreShort(s.clip.score) ?? s.clip.count}
                </span>
              </ClipThumb>
              <span className="flex items-center gap-2.5 p-3">
                <img src={s.emote.EmoteURL} alt="" className="h-7 w-7 object-contain" />
                <span className="flex flex-col">
                  <span className="text-sm font-semibold">{s.emote.Code} spike</span>
                  <span className="text-xs text-muted-foreground">
                    {formatClock(new Date(s.clip.time))} · {s.clip.count} reactions
                  </span>
                </span>
              </span>
            </Link>
          ))}
        </div>
      )}
    </section>
  );
}
