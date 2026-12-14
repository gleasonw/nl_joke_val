import {
  ClipTimeGroupings,
  ClipTimeSpans,
  SeriesParams,
  TimeGroupings,
} from "./types";
import z from "zod";
import createClient from "openapi-fetch";
import { paths } from "./schema";

export type DashboardURLState = {
  seriesParams?: SeriesParams;
  clickedUnixSeconds?: number;
  // set when a specific clip was picked (a spike card), so the player shows
  // that clip instead of looking one up near clickedUnixSeconds
  clipId?: string;
  series?: number[];
  from?: string;
  focusedEmote?: number;
};

const seriesParamsSchema = z.object({
  span: z
    .enum(["1 minute", "30 minutes", "1 hour", "9 hours"])
    .default("9 hours")
    .optional(),
  grouping: z
    .enum(["second", "minute", "hour", "day", "week", "month", "year"])
    .default("minute")
    .optional(),
  rollingAverage: z.coerce.number().optional(),
});

export const dashboardURLStateSchema: z.ZodType<DashboardURLState> = z.object({
  seriesParams: seriesParamsSchema.optional(),
  clickedUnixSeconds: z.number().optional(),
  clipId: z.string().optional(),
  series: z.array(z.coerce.number()).optional(),
  from: z.string().optional(),
  focusedEmote: z.coerce.number().optional(),
});

export const timeGroupings: NonNullable<TimeGroupings>[] = [
  "second",
  "minute",
  "hour",
  "day",
] as const;

export const clipTimeGroupings: NonNullable<ClipTimeGroupings>[] = [
  "25 seconds",
  "1 minute",
  "5 minutes",
  "15 minutes",
  "1 hour",
] as const;

export const clipTimeSpans: NonNullable<ClipTimeSpans>[] = [
  "9 hours",
  "1 week",
  "1 month",
  "1 year",
] as const;

let apiURL = "http://localhost:8000";

if (process.env.NODE_ENV === "production") {
  apiURL = "https://nljokeval-production.up.railway.app";
}

// lets local dev point at another API, e.g. VITE_API_URL=https://nljokeval-production.up.railway.app
if (import.meta.env.VITE_API_URL) {
  apiURL = import.meta.env.VITE_API_URL;
}

export { apiURL };

export const { GET } = createClient<paths>({
  baseUrl: apiURL,
  querySerializer: {
    array: { style: "form", explode: false },
  },
});

export const clipScoreExplanation =
  "How hard chat reacted: this emote's rate during the moment compared with a normal 10 seconds of emote use that stream. Higher is funnier, and it's comparable across small and big streams.";

// scores are a multiple of normal chat activity; 0 means not scored yet
export function formatClipScore(score: number | undefined): string | null {
  if (!score) {
    return null;
  }
  return `${score >= 10 ? score.toFixed(0) : score.toFixed(1)}×`;
}

// "7.7×" / "12×"; null when the clip isn't scored yet
export function formatScoreShort(score: number | undefined): string | null {
  if (!score) {
    return null;
  }
  return `${score >= 10 ? score.toFixed(0) : score.toFixed(1)}×`;
}

const compactNumber = new Intl.NumberFormat("en-US", {
  notation: "compact",
  maximumFractionDigits: 1,
});

export function formatCompact(n: number): string {
  return compactNumber.format(n);
}

// old grouped "tracking stocks" from before each emote was counted separately
export const retiredEmoteCodes = new Set(["lul_kekw_icant", "pog_pogcrazy_letsgo"]);
