package room

import (
	"crypto/rand"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/r3yc0n1c/tideweave/server/internal/sim"
)

const (
	DefaultIdleTTL = 60 * time.Second

	roomCodeLen = 6
	// Crockford-style alphabet with no 0/O/1/I.
	roomCodeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
)

var (
	ErrRoomFull     = errors.New("room: full")
	ErrRoomNotFound = errors.New("room: not found")
)

type Config struct {
	IdleTTL        time.Duration
	AllowedOrigins []string
}

type Hub struct {
	mu             sync.RWMutex
	rooms          map[string]*Room
	idleTTL        time.Duration
	allowedOrigins []string
	seq            uint64
}

func NewHub(cfg Config) *Hub {
	if cfg.IdleTTL <= 0 {
		cfg.IdleTTL = DefaultIdleTTL
	}
	return &Hub{
		rooms:          make(map[string]*Room),
		idleTTL:        cfg.IdleTTL,
		allowedOrigins: cfg.AllowedOrigins,
	}
}

func (h *Hub) Join(roomCode, userID string) (*Client, error) {
	if roomCode == "" || strings.EqualFold(roomCode, "quick") {
		return h.joinQuick(userID)
	}
	roomCode = strings.ToUpper(roomCode)
	if !validRoomCode(roomCode) {
		return nil, ErrRoomNotFound
	}
	r := h.getRoom(roomCode)
	if r == nil {
		return nil, ErrRoomNotFound
	}
	return r.join(userID)
}

func (h *Hub) Leave(c *Client) {
	if c == nil || c.room == nil || !c.left.CompareAndSwap(false, true) {
		return
	}
	select {
	case c.room.leaveCh <- c:
	case <-c.room.done:
	}
}

func (h *Hub) RoomCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms)
}

func (h *Hub) joinQuick(userID string) (*Client, error) {
	for {
		r := h.oldestOpenRoom()
		if r == nil {
			r = h.newRoom()
		}
		c, err := r.join(userID)
		if errors.Is(err, ErrRoomFull) || errors.Is(err, ErrRoomNotFound) {
			continue
		}
		return c, err
	}
}

func (h *Hub) oldestOpenRoom() *Room {
	h.mu.RLock()
	defer h.mu.RUnlock()
	var oldest *Room
	for _, r := range h.rooms {
		if r.closed || r.playerCount.Load() >= sim.MaxPlayers {
			continue
		}
		if oldest == nil || r.seq < oldest.seq {
			oldest = r
		}
	}
	return oldest
}

func (h *Hub) getRoom(code string) *Room {
	h.mu.RLock()
	defer h.mu.RUnlock()
	r := h.rooms[code]
	if r == nil || r.closed {
		return nil
	}
	return r
}

func (h *Hub) newRoom() *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	for {
		code := generateRoomCode()
		if _, exists := h.rooms[code]; exists {
			continue
		}
		h.seq++
		r := newRoom(h, code, h.seq, h.idleTTL)
		h.rooms[code] = r
		go r.run()
		return r
	}
}

func (h *Hub) shutdownRoom(r *Room) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r.closed = true
	if h.rooms[r.code] == r {
		delete(h.rooms, r.code)
	}
}

func generateRoomCode() string {
	var b [roomCodeLen]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Fallback keeps code generation total even if the entropy source fails.
		n := uint64(time.Now().UnixNano())
		for i := range b {
			b[i] = byte(n >> (i * 8))
		}
	}
	code := make([]byte, roomCodeLen)
	for i := range code {
		code[i] = roomCodeAlphabet[int(b[i])&31]
	}
	return string(code)
}

func validRoomCode(code string) bool {
	if len(code) != roomCodeLen {
		return false
	}
	for i := 0; i < len(code); i++ {
		if !strings.ContainsRune(roomCodeAlphabet, rune(code[i])) {
			return false
		}
	}
	return true
}
