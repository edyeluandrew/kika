/** Extract a 6-char room code from raw code input or an invite URL. */
export function extractRoomCode(input: string): string | null {
  const raw = input.trim();
  if (!raw) return null;

  // Full invite: https://kika-peach.vercel.app/rooms/VPGBN5
  const fromPath = raw.match(/\/rooms\/([A-Za-z0-9]{6})\b/i);
  if (fromPath?.[1]) {
    return fromPath[1].toUpperCase();
  }

  // Query style ?code=VPGBN5
  try {
    if (raw.includes("://") || raw.startsWith("http")) {
      const url = new URL(raw);
      const q = url.searchParams.get("code") || url.searchParams.get("room");
      if (q && /^[A-Za-z0-9]{6}$/.test(q)) return q.toUpperCase();
      const pathMatch = url.pathname.match(/\/rooms\/([A-Za-z0-9]{6})\b/i);
      if (pathMatch?.[1]) return pathMatch[1].toUpperCase();
    }
  } catch {
    // not a URL
  }

  // Bare code (allow spaces/dashes from display formatting)
  const compact = raw.toUpperCase().replace(/[^A-Z0-9]/g, "");
  if (/^[A-Z0-9]{6}$/.test(compact)) {
    return compact;
  }

  return null;
}
