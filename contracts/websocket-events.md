# Kika WebSocket Events

Phase 1 does not expose WebSocket endpoints yet.

This document defines the contract that later phases will implement.

## Endpoint (planned)

```text
wss://api.kika.app/ws/rooms/{roomCode}
```

## Envelope

Every event must include:

| Field | Type | Description |
| --- | --- | --- |
| `eventId` | string (UUID) | Unique event identifier |
| `eventType` | string | Event name |
| `roomId` | string (UUID) | Room identifier |
| `senderId` | string (UUID) \| null | Originating participant |
| `roomVersion` | integer | Monotonic room version |
| `serverTimestamp` | string (RFC3339) | Server event time |
| `payload` | object | Event-specific data |

## Planned event types

- `room.join`
- `room.leave`
- `room.closed`
- `participant.joined`
- `participant.left`
- `participant.ready`
- `participant.not_ready`
- `participant.buffering`
- `participant.recovered`
- `playback.play`
- `playback.pause`
- `playback.seek`
- `playback.sync`
- `playback.rate_changed`
- `playback.request`
- `playback.request_approved`
- `playback.request_rejected`
- `chat.message`
- `reaction.send`

Clients must ignore events with `roomVersion` older than their local room version.
