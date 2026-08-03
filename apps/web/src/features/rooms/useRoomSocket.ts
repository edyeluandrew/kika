"use client";

import { useEffect, useRef } from "react";
import type { PlaybackState, RoomEnvelope } from "@/schemas/rooms";
import { fetchSyncTicket, getWsBaseUrl } from "@/services/rooms-api";

type RoomSocketHandlers = {
  onPlayback: (state: PlaybackState, version: number) => void;
  onMembersChanged: () => void;
  onClosed: () => void;
  onError?: (message: string) => void;
};

export function useRoomSocket(code: string, enabled: boolean, handlers: RoomSocketHandlers) {
  const handlersRef = useRef(handlers);
  handlersRef.current = handlers;

  useEffect(() => {
    if (!enabled || !code) return;

    let closed = false;
    let socket: WebSocket | null = null;
    let reconnectTimer: number | undefined;
    let lastVersion = 0;

    async function connect() {
      if (closed) return;
      try {
        const ticket = await fetchSyncTicket(code);
        if (closed) return;
        const url = `${getWsBaseUrl()}${ticket.wsPath}?ticket=${encodeURIComponent(ticket.ticket)}`;
        socket = new WebSocket(url);

        socket.onmessage = (event) => {
          try {
            const raw = JSON.parse(String(event.data)) as RoomEnvelope;
            if (typeof raw.roomVersion === "number" && raw.roomVersion < lastVersion) {
              return;
            }
            if (typeof raw.roomVersion === "number") {
              lastVersion = raw.roomVersion;
            }

            const payload =
              typeof raw.payload === "string"
                ? (JSON.parse(raw.payload) as Record<string, unknown>)
                : ((raw.payload ?? {}) as Record<string, unknown>);

            if (raw.eventType.startsWith("playback.")) {
              handlersRef.current.onPlayback(
                {
                  status: String(payload.status ?? "paused"),
                  positionMs: Number(payload.positionMs ?? 0),
                  rate: Number(payload.rate ?? 1),
                  version: raw.roomVersion,
                  updatedAt: raw.serverTimestamp,
                },
                raw.roomVersion,
              );
              return;
            }
            if (
              raw.eventType === "participant.joined" ||
              raw.eventType === "participant.left"
            ) {
              handlersRef.current.onMembersChanged();
              return;
            }
            if (raw.eventType === "room.closed") {
              handlersRef.current.onClosed();
            }
          } catch {
            // ignore malformed frames
          }
        };

        socket.onclose = () => {
          if (closed) return;
          reconnectTimer = window.setTimeout(() => {
            void connect();
          }, 2500);
        };

        socket.onerror = () => {
          handlersRef.current.onError?.("Sync connection issue — retrying…");
        };
      } catch (err) {
        handlersRef.current.onError?.(
          err instanceof Error ? err.message : "Unable to open sync connection",
        );
        reconnectTimer = window.setTimeout(() => {
          void connect();
        }, 4000);
      }
    }

    void connect();

    return () => {
      closed = true;
      if (reconnectTimer) window.clearTimeout(reconnectTimer);
      socket?.close();
    };
  }, [code, enabled]);
}
