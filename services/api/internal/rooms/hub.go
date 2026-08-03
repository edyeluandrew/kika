package rooms

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type PlaybackStatus string

const (
	PlaybackPaused  PlaybackStatus = "paused"
	PlaybackPlaying PlaybackStatus = "playing"
)

type PlaybackState struct {
	Status     PlaybackStatus `json:"status"`
	PositionMs int64          `json:"positionMs"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	Rate       float64        `json:"rate"`
	Version    int64          `json:"version"`
}

func (p PlaybackState) EffectivePositionMs(now time.Time) int64 {
	pos := p.PositionMs
	if p.Status == PlaybackPlaying {
		elapsed := now.Sub(p.UpdatedAt).Milliseconds()
		if elapsed > 0 {
			pos += int64(float64(elapsed) * p.Rate)
		}
	}
	if pos < 0 {
		return 0
	}
	return pos
}

type Envelope struct {
	EventID         string          `json:"eventId"`
	EventType       string          `json:"eventType"`
	RoomID          string          `json:"roomId"`
	SenderID        *string         `json:"senderId"`
	RoomVersion     int64           `json:"roomVersion"`
	ServerTimestamp string          `json:"serverTimestamp"`
	Payload         json.RawMessage `json:"payload"`
}

type client struct {
	userID uuid.UUID
	conn   *websocket.Conn
	send   chan []byte
}

type roomRuntime struct {
	mu       sync.RWMutex
	roomID   string
	code     string
	playback PlaybackState
	clients  map[*client]struct{}
}

type Hub struct {
	mu    sync.RWMutex
	rooms map[string]*roomRuntime // keyed by uppercase code
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]*roomRuntime)}
}

func (h *Hub) ensure(code, roomID string) *roomRuntime {
	code = normalizeCode(code)
	h.mu.Lock()
	defer h.mu.Unlock()
	if rt, ok := h.rooms[code]; ok {
		if roomID != "" {
			rt.roomID = roomID
		}
		return rt
	}
	rt := &roomRuntime{
		roomID: roomID,
		code:   code,
		playback: PlaybackState{
			Status:     PlaybackPaused,
			PositionMs: 0,
			UpdatedAt:  time.Now().UTC(),
			Rate:       1,
			Version:    1,
		},
		clients: make(map[*client]struct{}),
	}
	h.rooms[code] = rt
	return rt
}

func (h *Hub) Snapshot(code string) PlaybackState {
	code = normalizeCode(code)
	h.mu.RLock()
	rt := h.rooms[code]
	h.mu.RUnlock()
	if rt == nil {
		return PlaybackState{
			Status:     PlaybackPaused,
			PositionMs: 0,
			UpdatedAt:  time.Now().UTC(),
			Rate:       1,
			Version:    0,
		}
	}
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	snap := rt.playback
	snap.PositionMs = snap.EffectivePositionMs(time.Now().UTC())
	snap.UpdatedAt = time.Now().UTC()
	return snap
}

func (h *Hub) ApplyPlayback(code, roomID string, senderID uuid.UUID, eventType string, positionMs int64) (PlaybackState, *Envelope, error) {
	rt := h.ensure(code, roomID)
	now := time.Now().UTC()

	rt.mu.Lock()
	defer rt.mu.Unlock()

	state := rt.playback
	state.PositionMs = state.EffectivePositionMs(now)
	state.UpdatedAt = now
	state.Version++
	if state.Rate <= 0 {
		state.Rate = 1
	}

	switch eventType {
	case "playback.play":
		state.Status = PlaybackPlaying
		if positionMs >= 0 {
			state.PositionMs = positionMs
		}
	case "playback.pause":
		state.Status = PlaybackPaused
		if positionMs >= 0 {
			state.PositionMs = positionMs
		}
	case "playback.seek", "playback.sync":
		if positionMs < 0 {
			positionMs = 0
		}
		state.PositionMs = positionMs
		// keep current status for seek/sync
	default:
		return state, nil, ErrInvalidPlayback
	}

	rt.playback = state
	sender := senderID.String()
	payload, _ := json.Marshal(map[string]any{
		"status":     state.Status,
		"positionMs": state.PositionMs,
		"rate":       state.Rate,
	})
	env := &Envelope{
		EventID:         uuid.NewString(),
		EventType:       eventType,
		RoomID:          rt.roomID,
		SenderID:        &sender,
		RoomVersion:     state.Version,
		ServerTimestamp: now.Format(time.RFC3339Nano),
		Payload:         payload,
	}
	h.broadcastLocked(rt, env)
	return state, env, nil
}

func (h *Hub) BroadcastParticipant(code, roomID, eventType string, senderID uuid.UUID, displayName string) {
	rt := h.ensure(code, roomID)
	sender := senderID.String()
	payload, _ := json.Marshal(map[string]any{
		"userId":      sender,
		"displayName": displayName,
	})
	env := &Envelope{
		EventID:         uuid.NewString(),
		EventType:       eventType,
		RoomID:          roomID,
		SenderID:        &sender,
		RoomVersion:     h.Snapshot(code).Version,
		ServerTimestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:         payload,
	}
	rt.mu.Lock()
	defer rt.mu.Unlock()
	h.broadcastLocked(rt, env)
}

func (h *Hub) broadcastLocked(rt *roomRuntime, env *Envelope) {
	raw, err := json.Marshal(env)
	if err != nil {
		return
	}
	for cl := range rt.clients {
		select {
		case cl.send <- raw:
		default:
			// drop slow clients
		}
	}
}

func (h *Hub) Register(code, roomID string, userID uuid.UUID, conn *websocket.Conn) *client {
	rt := h.ensure(code, roomID)
	cl := &client{
		userID: userID,
		conn:   conn,
		send:   make(chan []byte, 16),
	}
	rt.mu.Lock()
	rt.clients[cl] = struct{}{}
	snap := rt.playback
	snap.PositionMs = snap.EffectivePositionMs(time.Now().UTC())
	version := snap.Version
	roomUUID := rt.roomID
	rt.mu.Unlock()

	payload, _ := json.Marshal(map[string]any{
		"status":     snap.Status,
		"positionMs": snap.PositionMs,
		"rate":       snap.Rate,
	})
	env := Envelope{
		EventID:         uuid.NewString(),
		EventType:       "playback.sync",
		RoomID:          roomUUID,
		SenderID:        nil,
		RoomVersion:     version,
		ServerTimestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Payload:         payload,
	}
	if raw, err := json.Marshal(env); err == nil {
		select {
		case cl.send <- raw:
		default:
		}
	}

	go cl.writePump()
	go cl.readPump(h, code)
	return cl
}

func (h *Hub) unregister(code string, cl *client) {
	code = normalizeCode(code)
	h.mu.RLock()
	rt := h.rooms[code]
	h.mu.RUnlock()
	if rt == nil {
		return
	}
	rt.mu.Lock()
	if _, ok := rt.clients[cl]; ok {
		delete(rt.clients, cl)
		close(cl.send)
	}
	rt.mu.Unlock()
	_ = cl.conn.Close()
}

func (cl *client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = cl.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-cl.send:
			_ = cl.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = cl.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := cl.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = cl.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := cl.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (cl *client) readPump(h *Hub, code string) {
	defer h.unregister(code, cl)
	cl.conn.SetReadLimit(4096)
	_ = cl.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	cl.conn.SetPongHandler(func(string) error {
		_ = cl.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	for {
		if _, _, err := cl.conn.ReadMessage(); err != nil {
			return
		}
	}
}
