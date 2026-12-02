import { useStreamWinners } from "@/hooks";
import { StreamWinner } from "@/types";
import { createFileRoute, Link } from "@tanstack/react-router";
import clsx from "clsx";
import React, { useMemo } from "react";
import { z } from "zod";

const firstYear = 2023;
const thisYear = new Date().getUTCFullYear();
const years = Array.from(
  { length: thisYear - firstYear + 1 },
  (_, i) => firstYear + i,
);

export const Route = createFileRoute("/year")({
  component: YearInChat,
  validateSearch: z.object({
    year: z.coerce.number().int().min(firstYear).max(thisYear).optional(),
  }),
});

const DAY_MS = 24 * 60 * 60 * 1000;
const weekdayLabels = ["", "Mon", "", "Wed", "", "Fri", ""];
const monthNames = [
  "Jan", "Feb", "Mar", "Apr", "May", "Jun",
  "Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
];

function dayKey(d: Date) {
  return d.toISOString().slice(0, 10);
}

function formatDay(d: Date) {
  return d.toLocaleDateString("en-US", {
    weekday: "short",
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  });
}

type Cell = { date: Date; winner?: StreamWinner } | null;

function buildWeeks(year: number, winners: StreamWinner[]) {
  const byDay = new Map(winners.map((w) => [w.day.slice(0, 10), w]));
  const start = Date.UTC(year, 0, 1);
  const end = Date.UTC(year + 1, 0, 1);
  const lead = new Date(start).getUTCDay(); // weeks start on Sunday

  const cells: Cell[] = Array.from({ length: lead }, () => null);
  for (let t = start; t < end; t += DAY_MS) {
    const date = new Date(t);
    cells.push({ date, winner: byDay.get(dayKey(date)) });
  }

  const weeks: Cell[][] = [];
  for (let i = 0; i < cells.length; i += 7) {
    weeks.push(cells.slice(i, i + 7));
  }

  // which column each month starts in
  const monthStarts = monthNames.map((name, m) => ({
    name,
    col: Math.floor((lead + (Date.UTC(year, m, 1) - start) / DAY_MS) / 7),
  }));

  return { weeks, monthStarts };
}

type Superlative = {
  label: string;
  value: string;
  sub: string;
  emoteUrl: string;
  day?: string;
};

function superlatives(winners: StreamWinner[]): Superlative[] {
  if (winners.length === 0) {
    return [];
  }
  const out: Superlative[] = [];

  // longest run of consecutive streams won by the same emote
  let best = { code: "", url: "", length: 0, from: "", to: "" };
  let run = { ...best };
  for (const w of winners) {
    if (w.code === run.code) {
      run = { ...run, length: run.length + 1, to: w.day };
    } else {
      run = { code: w.code, url: w.emote_url, length: 1, from: w.day, to: w.day };
    }
    if (run.length > best.length) {
      best = run;
    }
  }
  out.push({
    label: "Longest win streak",
    value: `${best.code} · ${best.length} streams`,
    sub:
      best.length > 1
        ? `${formatDay(new Date(best.from))} – ${formatDay(new Date(best.to))}`
        : formatDay(new Date(best.from)),
    emoteUrl: best.url,
    day: best.from,
  });

  const blowout = winners.reduce((a, b) =>
    b.sum / b.total > a.sum / a.total ? b : a,
  );
  out.push({
    label: "Biggest blowout",
    value: `${blowout.code} · ${Math.round((blowout.sum / blowout.total) * 100)}% of chat`,
    sub: formatDay(new Date(blowout.day)),
    emoteUrl: blowout.emote_url,
    day: blowout.day,
  });

  const closest = winners.reduce((a, b) =>
    b.sum / b.total < a.sum / a.total ? b : a,
  );
  out.push({
    label: "Closest race",
    value: `${closest.code} won with ${Math.round((closest.sum / closest.total) * 100)}%`,
    sub: formatDay(new Date(closest.day)),
    emoteUrl: closest.emote_url,
    day: closest.day,
  });

  const busiest = winners.reduce((a, b) => (b.total > a.total ? b : a));
  out.push({
    label: "Busiest chat",
    value: `${busiest.total.toLocaleString("en-US")} emotes`,
    sub: `${formatDay(new Date(busiest.day))} · won by ${busiest.code}`,
    emoteUrl: busiest.emote_url,
    day: busiest.day,
  });

  return out;
}

function YearInChat() {
  const { year = thisYear } = Route.useSearch();
  const { data: winners, isLoading, isError } = useStreamWinners(year);
  const [focused, setFocused] = React.useState<StreamWinner | null>(null);

  const { weeks, monthStarts } = useMemo(
    () => buildWeeks(year, winners ?? []),
    [year, winners],
  );

  const legend = useMemo(() => {
    const counts = new Map<string, { w: StreamWinner; n: number }>();
    for (const w of winners ?? []) {
      const entry = counts.get(w.code);
      counts.set(w.code, { w, n: (entry?.n ?? 0) + 1 });
    }
    return [...counts.values()].sort((a, b) => b.n - a.n);
  }, [winners]);

  const supers = useMemo(() => superlatives(winners ?? []), [winners]);

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-end gap-4">
        <div className="flex flex-col gap-1.5">
          <h1 className="text-4xl font-bold tracking-tight">{year} in chat</h1>
          <p className="text-[15px] text-muted-foreground">
            Every stream, coloured by the emote chat used most. Click a day to
            open that stream.
          </p>
        </div>
        <div
          role="group"
          aria-label="Year"
          className="ml-auto flex flex-wrap gap-1 rounded-xl bg-card p-1"
        >
          {years.map((y) => (
            <Link
              key={y}
              to="/year"
              search={{ year: y }}
              className={clsx(
                "rounded-lg px-3.5 py-2.5 text-sm font-semibold",
                y === year
                  ? "bg-brand text-background"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              {y}
            </Link>
          ))}
        </div>
      </div>

      <section
        aria-label="Calendar"
        className="flex flex-col gap-4 rounded-2xl border border-border bg-card p-5"
      >
        {isLoading ? (
          <div className="h-36 animate-pulse rounded-lg bg-secondary" />
        ) : isError ? (
          <p className="py-6 text-muted-foreground">
            Couldn’t load the stream winners. Try again in a bit.
          </p>
        ) : (winners ?? []).length === 0 ? (
          <div className="flex flex-col items-start gap-3 py-6">
            <p className="text-muted-foreground">
              No streams recorded in {year}.
            </p>
            {year > firstYear ? (
              <Link
                to="/year"
                search={{ year: year - 1 }}
                className="rounded-lg bg-secondary px-4 py-2.5 text-sm font-semibold"
              >
                See {year - 1}
              </Link>
            ) : null}
          </div>
        ) : (
          <>
            <div className="overflow-x-auto pb-1">
              <div className="flex min-w-[860px] gap-1.5">
                <div className="grid grid-rows-[14px_repeat(7,14px)] gap-[3px] pr-1 text-[10px] text-muted-foreground">
                  <span />
                  {weekdayLabels.map((l, i) => (
                    <span key={i} className="leading-[14px]">
                      {l}
                    </span>
                  ))}
                </div>
                <div className="flex flex-1 flex-col gap-[3px]">
                  <div
                    className="relative h-[14px] text-[11px] text-muted-foreground"
                    aria-hidden="true"
                  >
                    {monthStarts.map((m) => (
                      <span
                        key={m.name}
                        className="absolute"
                        style={{ left: `${(m.col / weeks.length) * 100}%` }}
                      >
                        {m.name}
                      </span>
                    ))}
                  </div>
                  <div
                    className="grid gap-[3px]"
                    style={{
                      gridTemplateColumns: `repeat(${weeks.length}, minmax(10px, 1fr))`,
                    }}
                  >
                    {weeks.map((week, wi) => (
                      <div key={wi} className="grid grid-rows-[repeat(7,14px)] gap-[3px]">
                        {Array.from({ length: 7 }, (_, di) => (
                          <DayCell
                            key={di}
                            cell={week[di] ?? null}
                            onFocus={setFocused}
                          />
                        ))}
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </div>

            <p className="min-h-6 text-sm" aria-live="polite">
              {focused ? (
                <span className="inline-flex items-center gap-2">
                  <img
                    src={focused.emote_url}
                    alt=""
                    className="h-6 w-6 object-contain"
                  />
                  <span>
                    <strong>{formatDay(new Date(focused.day))}</strong> —{" "}
                    {focused.code} won with{" "}
                    {focused.sum.toLocaleString("en-US")} (
                    {Math.round((focused.sum / focused.total) * 100)}% of{" "}
                    {focused.total.toLocaleString("en-US")} emotes)
                  </span>
                </span>
              ) : (
                <span className="text-muted-foreground">
                  Hover a day for details.
                </span>
              )}
            </p>

            <div className="flex flex-wrap gap-x-4 gap-y-2 text-[13px]">
              {legend.map(({ w, n }) => (
                <span key={w.code} className="inline-flex items-center gap-1.5">
                  <span
                    className="h-3 w-3 rounded-[3px]"
                    style={{ background: w.hex_color }}
                  />
                  <img src={w.emote_url} alt="" className="h-5 w-5 object-contain" />
                  {w.code}
                  <span className="text-muted-foreground">
                    {n} {n === 1 ? "win" : "wins"}
                  </span>
                </span>
              ))}
              <span className="inline-flex items-center gap-1.5 text-muted-foreground">
                <span className="h-3 w-3 rounded-[3px] bg-secondary" />
                no stream
              </span>
            </div>
          </>
        )}
      </section>

      {supers.length > 0 ? (
        <section
          aria-label="Year superlatives"
          className="grid grid-cols-1 gap-3.5 sm:grid-cols-2 xl:grid-cols-4"
        >
          {supers.map((s) => (
            <Link
              key={s.label}
              to="/"
              search={{ from: s.day }}
              className="flex items-center gap-3 rounded-2xl border border-border bg-card p-4 hover:border-muted-foreground"
            >
              <img src={s.emoteUrl} alt="" className="h-12 w-12 object-contain" />
              <span className="flex flex-col gap-0.5">
                <span className="text-xs uppercase tracking-[0.08em] text-muted-foreground">
                  {s.label}
                </span>
                <span className="text-lg font-bold">{s.value}</span>
                <span className="text-[13px] text-muted-foreground">{s.sub}</span>
              </span>
            </Link>
          ))}
        </section>
      ) : null}
    </div>
  );
}

function DayCell({
  cell,
  onFocus,
}: {
  cell: Cell;
  onFocus: (w: StreamWinner | null) => void;
}) {
  if (!cell) {
    return <span />;
  }
  if (!cell.winner) {
    return (
      <span
        className="rounded-[3px] bg-secondary"
        title={`${formatDay(cell.date)} · no stream`}
      />
    );
  }
  const w = cell.winner;
  return (
    <Link
      to="/"
      search={{ from: w.day }}
      aria-label={`${formatDay(cell.date)}: ${w.code} won`}
      title={`${formatDay(cell.date)} · ${w.code}`}
      onMouseEnter={() => onFocus(w)}
      onFocus={() => onFocus(w)}
      className="rounded-[3px] outline-offset-1 hover:outline hover:outline-2 hover:outline-foreground"
      style={{ background: w.hex_color }}
    />
  );
}
