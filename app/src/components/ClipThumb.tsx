import { useClipThumbnail } from "@/hooks";
import { Play } from "lucide-react";
import React from "react";
import { cn } from "@/lib/utils";

// a 16:9 clip thumbnail; fetches the thumbnail url when the api didn't include one
export function ClipThumb({
  clipId,
  thumbnail,
  className,
  children,
}: {
  clipId: string;
  thumbnail?: string;
  className?: string;
  children?: React.ReactNode;
}) {
  return (
    <span
      className={cn(
        "relative flex aspect-video w-full items-center justify-center overflow-hidden rounded-lg bg-secondary",
        className,
      )}
    >
      {thumbnail ? (
        <ThumbImage url={thumbnail} />
      ) : (
        <FetchedThumb clipId={clipId} />
      )}
      <Play
        className="absolute h-8 w-8 fill-white/80 text-white/80 drop-shadow"
        aria-hidden="true"
      />
      {children}
    </span>
  );
}

function FetchedThumb({ clipId }: { clipId: string }) {
  const { data } = useClipThumbnail(clipId);
  if (!data?.thumbnail_url) {
    return <span className="absolute inset-0 animate-pulse bg-secondary" />;
  }
  return <ThumbImage url={data.thumbnail_url} />;
}

function ThumbImage({ url }: { url: string }) {
  // older twitch thumbnail urls 404; fall back to the plain tile
  const [failed, setFailed] = React.useState(false);
  if (failed) {
    return null;
  }
  return (
    <img
      src={url}
      alt=""
      loading="lazy"
      onError={() => setFailed(true)}
      className="absolute inset-0 h-full w-full object-cover"
    />
  );
}
