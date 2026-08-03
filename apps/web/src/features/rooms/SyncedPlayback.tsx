"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import type { PlaybackState } from "@/schemas/rooms";

type YTPlayer = {
  playVideo: () => void;
  pauseVideo: () => void;
  seekTo: (seconds: number, allowSeekAhead: boolean) => void;
  getCurrentTime: () => number;
  getPlayerState: () => number;
  destroy: () => void;
};

declare global {
  interface Window {
    YT?: {
      Player: new (
        element: HTMLElement,
        config: {
          videoId: string;
          playerVars?: Record<string, number | string>;
          events?: {
            onReady?: () => void;
            onStateChange?: (event: { data: number }) => void;
          };
        },
      ) => YTPlayer;
      PlayerState: { PLAYING: number; PAUSED: number; BUFFERING: number; ENDED: number };
    };
    onYouTubeIframeAPIReady?: () => void;
  }
}

function extractYouTubeId(embedUrl?: string | null): string | null {
  if (!embedUrl) return null;
  try {
    const url = new URL(embedUrl);
    if (url.hostname.includes("youtu.be")) {
      return url.pathname.replace("/", "") || null;
    }
    const fromPath = url.pathname.match(/\/embed\/([^/?]+)/);
    if (fromPath?.[1]) return fromPath[1];
    return url.searchParams.get("v");
  } catch {
    return null;
  }
}

function loadYouTubeApi(): Promise<void> {
  if (typeof window === "undefined") return Promise.resolve();
  if (window.YT?.Player) return Promise.resolve();
  return new Promise((resolve) => {
    const existing = document.querySelector('script[src="https://www.youtube.com/iframe_api"]');
    if (existing) {
      const prev = window.onYouTubeIframeAPIReady;
      window.onYouTubeIframeAPIReady = () => {
        prev?.();
        resolve();
      };
      return;
    }
    const tag = document.createElement("script");
    tag.src = "https://www.youtube.com/iframe_api";
    window.onYouTubeIframeAPIReady = () => resolve();
    document.body.appendChild(tag);
  });
}

function formatMs(ms: number): string {
  const total = Math.max(0, Math.floor(ms / 1000));
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${m}:${String(s).padStart(2, "0")}`;
}

type Props = {
  embedUrl?: string | null;
  isHost: boolean;
  playback: PlaybackState;
  onHostAction: (action: "play" | "pause" | "seek" | "sync", positionMs: number) => void;
  busy?: boolean;
};

export function SyncedPlayback({ embedUrl, isHost, playback, onHostAction, busy }: Props) {
  const videoId = useMemo(() => extractYouTubeId(embedUrl), [embedUrl]);
  const mountRef = useRef<HTMLDivElement | null>(null);
  const playerRef = useRef<YTPlayer | null>(null);
  const applyingRef = useRef(false);
  const lastVersionRef = useRef(0);
  const [ready, setReady] = useState(false);
  const [localMs, setLocalMs] = useState(playback.positionMs);
  const [sliderMs, setSliderMs] = useState(playback.positionMs);
  const durationCapMs = 3 * 60 * 60 * 1000;

  // Keep a local ticking clock when playing (virtual mode & UI).
  useEffect(() => {
    setLocalMs(playback.positionMs);
    setSliderMs(playback.positionMs);
    if (playback.status !== "playing") return;
    const started = Date.now();
    const base = playback.positionMs;
    const rate = playback.rate || 1;
    const timer = window.setInterval(() => {
      setLocalMs(base + (Date.now() - started) * rate);
    }, 250);
    return () => window.clearInterval(timer);
  }, [playback.status, playback.positionMs, playback.rate, playback.version]);

  useEffect(() => {
    if (!videoId || !mountRef.current) return;
    let destroyed = false;

    void loadYouTubeApi().then(() => {
      if (destroyed || !mountRef.current || !window.YT) return;
      playerRef.current?.destroy();
      playerRef.current = new window.YT.Player(mountRef.current, {
        videoId,
        playerVars: {
          autoplay: 0,
          controls: isHost ? 1 : 0,
          rel: 0,
          modestbranding: 1,
          enablejsapi: 1,
          origin: window.location.origin,
        },
        events: {
          onReady: () => setReady(true),
        },
      });
    });

    return () => {
      destroyed = true;
      playerRef.current?.destroy();
      playerRef.current = null;
      setReady(false);
    };
  }, [videoId, isHost]);

  // Apply remote / authoritative playback to YouTube player.
  useEffect(() => {
    const player = playerRef.current;
    if (!player || !ready) return;
    if (playback.version && playback.version < lastVersionRef.current) return;
    lastVersionRef.current = playback.version || lastVersionRef.current;

    applyingRef.current = true;
    const targetSec = playback.positionMs / 1000;
    try {
      const current = player.getCurrentTime();
      if (Math.abs(current - targetSec) > 1.25) {
        player.seekTo(targetSec, true);
      }
      if (playback.status === "playing") {
        player.playVideo();
      } else {
        player.pauseVideo();
      }
    } catch {
      // player may not be fully ready
    }
    window.setTimeout(() => {
      applyingRef.current = false;
    }, 400);
  }, [playback, ready]);

  // Host: push local YouTube control intentions via interval sampling when using native controls.
  useEffect(() => {
    if (!isHost || !videoId || !ready || !playerRef.current) return;
    const player = playerRef.current;
    const timer = window.setInterval(() => {
      if (applyingRef.current || busy) return;
      try {
        const state = player.getPlayerState();
        const posMs = Math.round(player.getCurrentTime() * 1000);
        const playing = state === window.YT?.PlayerState.PLAYING;
        const desired = playback.status === "playing";
        if (playing !== desired) {
          onHostAction(playing ? "play" : "pause", posMs);
          return;
        }
        if (Math.abs(posMs - localMs) > 1500) {
          onHostAction("seek", posMs);
        }
      } catch {
        // ignore
      }
    }, 1200);
    return () => window.clearInterval(timer);
  }, [isHost, videoId, ready, busy, playback.status, localMs, onHostAction]);

  function hostPlay() {
    onHostAction("play", Math.round(localMs));
  }

  function hostPause() {
    onHostAction("pause", Math.round(localMs));
  }

  function hostSeek(next: number) {
    onHostAction("seek", Math.round(next));
  }

  return (
    <div className="mt-10 space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 className="text-lg text-[var(--sand)]">Synced playback</h2>
          <p className="mt-1 text-sm text-[color:rgba(247,243,236,0.55)]">
            Host controls play/pause/seek. Everyone else follows in real time.
          </p>
        </div>
        <p className="text-sm text-[var(--teal)]">
          {playback.status === "playing" ? "Playing" : "Paused"} · {formatMs(localMs)}
        </p>
      </div>

      {videoId ? (
        <div className="overflow-hidden rounded-md border border-[color:rgba(247,243,236,0.15)] bg-black">
          <div className="aspect-video w-full" ref={mountRef} />
        </div>
      ) : (
        <div className="rounded-md border border-[color:rgba(247,243,236,0.15)] bg-[color:rgba(7,21,28,0.75)] px-5 py-8">
          <p className="text-sm text-[color:rgba(247,243,236,0.75)]">
            No in-app stream for this title. Use this shared timer — when the host presses Play,
            everyone starts their external app together.
          </p>
          <div className="mt-6 h-2 overflow-hidden rounded-full bg-[color:rgba(247,243,236,0.12)]">
            <div
              className="h-full bg-[var(--amber)] transition-all"
              style={{ width: `${Math.min(100, (localMs / durationCapMs) * 100)}%` }}
            />
          </div>
        </div>
      )}

      {isHost ? (
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            disabled={busy}
            onClick={hostPlay}
            className="rounded-md bg-[var(--amber)] px-4 py-2 text-sm font-semibold text-[var(--ink)] disabled:opacity-60"
          >
            Play
          </button>
          <button
            type="button"
            disabled={busy}
            onClick={hostPause}
            className="rounded-md border border-[color:rgba(247,243,236,0.35)] px-4 py-2 text-sm text-[var(--paper)] disabled:opacity-60"
          >
            Pause
          </button>
          <label className="flex flex-1 items-center gap-3 text-sm text-[color:rgba(247,243,236,0.7)]">
            Seek
            <input
              type="range"
              min={0}
              max={durationCapMs}
              value={Math.min(sliderMs, durationCapMs)}
              onChange={(event) => setSliderMs(Number(event.target.value))}
              onMouseUp={() => hostSeek(sliderMs)}
              onTouchEnd={() => hostSeek(sliderMs)}
              className="w-full"
            />
          </label>
        </div>
      ) : (
        <p className="text-sm text-[color:rgba(247,243,236,0.55)]">
          Following the host — wait for play/pause/seek updates.
        </p>
      )}
    </div>
  );
}
