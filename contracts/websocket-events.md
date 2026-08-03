# Kika WebSocket Events

Phase 6 exposes room WebSockets for participant updates and host-driven playback sync.

## Endpoint

```text
GET /ws/rooms/{roomCode}?ticket={accessJwt}
```

- Ticket is issued by `POST /api/v1/rooms/{code}/sync-ticket` (auth required).
- Direct connection to the API origin (do not rely on the Next.js `/kika-api` proxy for WS).

## Envelope

| Field | Type | Description |
| --- | --- | --- |
| `eventId` | string (UUID) | Unique event identifier |
| `eventType` | string | Event name |
| `roomId` | string (UUID) | Room identifier |
| `senderId` | string (UUID) \| null | Originating participant |
| `roomVersion` | integer | Monotonic room version |
| `serverTimestamp` | string (RFC3339) | Server event time |
| `payload` | object | Event-specific data |

## Implemented event types (Phase 6)

- `participant.joined` / `participant.left`
- `room.closed`
- `playback.play` / `playback.pause` / `playback.seek` / `playback.sync`

Playback payload:

```json
{ "status": "playing|paused", "positionMs": 0, "rate": 1 }
```

Host-only control: `POST /api/v1/rooms/{code}/playback` body `{ "action": "play|pause|seek|sync", "positionMs": 0 }`.

Clients must ignore events with `roomVersion` older than their local room version.

## Planned later

- `participant.ready` / buffering recovery
- `chat.message` / `reaction.send`
- Redis-backed room state (Phase 8)
