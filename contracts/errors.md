# Kika API Error Codes

All error responses use:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable explanation.",
    "details": null
  },
  "requestId": "req_123"
}
```

## Phase 1–2 codes

| Code | HTTP | Meaning |
| --- | --- | --- |
| `INTERNAL_ERROR` | 500 | Unexpected server failure |
| `NOT_READY` | 503 | Readiness check failed |
| `VALIDATION_ERROR` | 400 | Request validation failed |
| `UNAUTHORIZED` | 401 | Authentication required or session expired |
| `FORBIDDEN` | 403 | Authenticated but not permitted |
| `NOT_FOUND` | 404 | Resource not found |
| `EMAIL_TAKEN` | 409 | Email already registered |
| `INVALID_CREDENTIALS` | 401 | Email or password is incorrect |
| `USER_INACTIVE` | 403 | Account is inactive |
| `RATE_LIMITED` | 429 | Too many authentication attempts |

## Planned codes (later phases)

| Code | Meaning |
| --- | --- |
| `ROOM_NOT_FOUND` | Watch room does not exist |
| `ROOM_FULL` | Room membership limit reached |
| `ROOM_CLOSED` | Room is no longer joinable |
| `NOT_ROOM_MEMBER` | Caller is not a room member |
| `HOST_REQUIRED` | Action requires host privileges |
| `SOURCE_NOT_PLAYABLE` | Movie source cannot be played in-app |
| `SOURCE_PENDING_REVIEW` | Source awaits admin approval |
| `PROVIDER_UNAVAILABLE` | Upstream provider call failed |

Never expose stack traces, SQL errors, or provider secrets to clients.
