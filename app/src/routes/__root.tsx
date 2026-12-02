import { createRootRoute, Link, Outlet } from "@tanstack/react-router";
import { TanStackRouterDevtools } from "@tanstack/router-devtools";
import { dashboardURLStateSchema } from "../utils";
import React from "react";
import { Info } from "lucide-react";
import { useLiveStatus } from "@/hooks";

const navLinkClass =
  "rounded-lg px-3.5 py-2.5 text-sm text-muted-foreground transition-colors hover:text-foreground";
const navActiveProps = {
  className: "bg-secondary font-semibold text-foreground",
};

export const Route = createRootRoute({
  validateSearch: dashboardURLStateSchema,
  component: () => (
    <div className="min-h-screen">
      <header className="mx-auto flex max-w-screen-xl flex-wrap items-center gap-4 px-4 pb-2 pt-5 sm:px-7">
        <Link to="/" className="flex items-center gap-2.5">
          <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-brand text-[15px] font-bold text-background">
            NL
          </span>
          <span className="text-xl font-bold tracking-tight">
            chat control room
          </span>
        </Link>
        <LiveStatus />
        <nav aria-label="Main" className="ml-auto flex flex-wrap gap-1">
          <Link
            to="/"
            className={navLinkClass}
            activeProps={navActiveProps}
            activeOptions={{ exact: true, includeSearch: false }}
          >
            Stream
          </Link>
          <Link
            to="/all-time"
            className={navLinkClass}
            activeProps={navActiveProps}
          >
            Hall of fame
          </Link>
          <Link to="/year" className={navLinkClass} activeProps={navActiveProps}>
            Year in chat
          </Link>
          <Link
            to="/about"
            className={navLinkClass}
            activeProps={navActiveProps}
            aria-label="About"
          >
            <Info className="h-5 w-5" />
          </Link>
        </nav>
      </header>
      <main className="mx-auto max-w-screen-xl px-4 pb-12 pt-4 sm:px-7">
        <Outlet />
      </main>
      <TanStackRouterDevtools />
    </div>
  ),
});

export function LiveStatus() {
  const { data: nlIsLive } = useLiveStatus();
  if (nlIsLive) {
    return (
      <a
        href="https://twitch.tv/northernlion"
        target="_blank"
        rel="noreferrer"
        className="inline-flex items-center gap-2 rounded-full bg-[#1C2A12] px-3 py-1.5 text-[13px] font-semibold text-brand"
      >
        <span className="h-2 w-2 animate-pulse rounded-full bg-brand" />
        LIVE
      </a>
    );
  }
  return (
    <span className="rounded-full bg-secondary px-3 py-1.5 text-[13px] text-muted-foreground">
      Offline
    </span>
  );
}
