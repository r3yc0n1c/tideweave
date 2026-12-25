package room_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/r3yc0n1c/tideweave/server/internal/proto"
	"github.com/r3yc0n1c/tideweave/server/internal/room"
	"github.com/r3yc0n1c/tideweave/server/internal/sim"
)

func waitRoomsGone(t *testing.T, hub *room.Hub) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for hub.RoomCount() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("rooms still active: %d", hub.RoomCount())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestQuickChillFillsRoomsAndInviteCode(t *testing.T) {
	hub := room.NewHub(room.Config{IdleTTL: 50 * time.Millisecond})
	var clients []*room.Client
	t.Cleanup(func() {
		for _, c := range clients {
			hub.Leave(c)
		}
		waitRoomsGone(t, hub)
	})

	seenSlots := map[int]bool{}
	var firstCode string
	for i := 0; i < sim.MaxPlayers; i++ {
		c, err := hub.Join("quick", fmt.Sprintf("u%d", i))
		if err != nil {
			t.Fatalf("Join quick %d: %v", i, err)
		}
		clients = append(clients, c)
		if len(c.RoomCode) != 6 || strings.ContainsAny(c.RoomCode, "0O1I") {
			t.Fatalf("invalid room code %q", c.RoomCode)
		}
		if i == 0 {
			firstCode = c.RoomCode
		} else if c.RoomCode != firstCode {
			t.Fatalf("quick join %d went to %q, want %q", i, c.RoomCode, firstCode)
		}
		if seenSlots[c.Slot] {
			t.Fatalf("duplicate slot %d", c.Slot)
		}
		seenSlots[c.Slot] = true
	}

	fifth, err := hub.Join("quick", "u4")
	if err != nil {
		t.Fatalf("Join quick fifth: %v", err)
	}
	clients = append(clients, fifth)
	if fifth.RoomCode == firstCode {
		t.Fatalf("fifth quick join reused full room %q", firstCode)
	}
	if fifth.Slot != 0 {
		t.Fatalf("fifth quick slot = %d, want 0 in new room", fifth.Slot)
	}

	invited, err := hub.Join(fifth.RoomCode, "u5")
	if err != nil {
		t.Fatalf("Join invite code: %v", err)
	}
	clients = append(clients, invited)
	if invited.RoomCode != fifth.RoomCode || invited.Slot != 1 {
		t.Fatalf("invite join got room=%q slot=%d, want %q slot 1", invited.RoomCode, invited.Slot, fifth.RoomCode)
	}

	if _, err := hub.Join(firstCode, "overflow"); !errors.Is(err, room.ErrRoomFull) {
		t.Fatalf("Join full room error = %v, want ErrRoomFull", err)
	}
}

func TestSlowConsumerDoesNotStallHealthyClient(t *testing.T) {
	hub := room.NewHub(room.Config{IdleTTL: 50 * time.Millisecond})
	slow, err := hub.Join("quick", "slow")
	if err != nil {
		t.Fatalf("Join slow: %v", err)
	}
	healthy, err := hub.Join("quick", "healthy")
	if err != nil {
		t.Fatalf("Join healthy: %v", err)
	}
	t.Cleanup(func() {
		hub.Leave(slow)
		hub.Leave(healthy)
		waitRoomsGone(t, hub)
	})

	if slow.RoomCode != healthy.RoomCode {
		t.Fatalf("clients in different rooms: %q vs %q", slow.RoomCode, healthy.RoomCode)
	}
	if got := cap(slow.Messages()); got != 8 {
		t.Fatalf("outbound channel cap = %d, want 8", got)
	}

	deadline := time.Now().Add(3 * time.Second)
	for len(slow.Messages()) < cap(slow.Messages()) {
		if time.Now().After(deadline) {
			t.Fatalf("slow client channel did not fill, len=%d", len(slow.Messages()))
		}
		select {
		case msg := <-healthy.Messages():
			if msg.Binary && len(msg.Data) > 0 && msg.Data[0] == proto.OpSnapshot {
				if _, err := proto.DecodeSnapshot(msg.Data); err != nil {
					t.Fatalf("decode healthy snapshot: %v", err)
				}
			}
		case <-time.After(10 * time.Millisecond):
		}
	}

	end := time.Now().Add(250 * time.Millisecond)
	snapshots := 0
	for time.Now().Before(end) {
		select {
		case msg := <-healthy.Messages():
			if msg.Binary && len(msg.Data) > 0 && msg.Data[0] == proto.OpSnapshot {
				if _, err := proto.DecodeSnapshot(msg.Data); err != nil {
					t.Fatalf("decode healthy snapshot: %v", err)
				}
				snapshots++
			}
		case <-time.After(time.Until(end)):
		}
	}
	if snapshots < 3 {
		t.Fatalf("healthy client got %d snapshots in 250ms after slow client stalled, want >= 3", snapshots)
	}
}

func TestRoomGCStopsGoroutine(t *testing.T) {
	time.Sleep(20 * time.Millisecond)
	baseline := runtime.NumGoroutine()

	hub := room.NewHub(room.Config{IdleTTL: 40 * time.Millisecond})
	c, err := hub.Join("quick", "solo")
	if err != nil {
		t.Fatalf("Join: %v", err)
	}
	code := c.RoomCode
	hub.Leave(c)

	deadline := time.Now().Add(3 * time.Second)
	for hub.RoomCount() != 0 || runtime.NumGoroutine() > baseline {
		if time.Now().After(deadline) {
			t.Fatalf("room GC leaked: rooms=%d goroutines=%d baseline=%d", hub.RoomCount(), runtime.NumGoroutine(), baseline)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if _, err := hub.Join(code, "late"); !errors.Is(err, room.ErrRoomNotFound) {
		t.Fatalf("Join after GC error = %v, want ErrRoomNotFound", err)
	}
}

func TestJoinVsIdleGCRace(t *testing.T) {
	const idleTTL = 500 * time.Microsecond
	hub := room.NewHub(room.Config{IdleTTL: idleTTL})
	t.Cleanup(func() { waitRoomsGone(t, hub) })

	const rounds = 60
	errCh := make(chan error, rounds*4)
	var wg sync.WaitGroup
	for round := 0; round < rounds; round++ {
		seed, err := hub.Join("quick", fmt.Sprintf("seed-%d", round))
		if err != nil {
			t.Fatalf("seed Join round %d: %v", round, err)
		}
		code := seed.RoomCode
		hub.Leave(seed)

		for g := 0; g < 4; g++ {
			wg.Add(1)
			go func(round, g int) {
				defer wg.Done()
				time.Sleep(time.Duration(g) * idleTTL)
				for attempt := 0; attempt < 2; attempt++ {
					c, err := hub.Join(code, fmt.Sprintf("racer-%d-%d-%d", round, g, attempt))
					if err == nil {
						hub.Leave(c)
						continue
					}
					if !errors.Is(err, room.ErrRoomNotFound) && !errors.Is(err, room.ErrRoomFull) {
						errCh <- fmt.Errorf("round %d goroutine %d: %w", round, g, err)
						return
					}
				}
			}(round, g)
		}
		wg.Wait()

		deadline := time.Now().Add(time.Second)
		for hub.RoomCount() != 0 {
			if time.Now().After(deadline) {
				t.Fatalf("round %d: room did not GC", round)
			}
			time.Sleep(50 * time.Microsecond)
		}
	}
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
}

func TestDebugMetricsOnlyForSubscribedClients(t *testing.T) {
	hub := room.NewHub(room.Config{IdleTTL: 50 * time.Millisecond})
	debugClient, err := hub.Join("quick", "debug")
	if err != nil {
		t.Fatalf("Join debug: %v", err)
	}
	normalClient, err := hub.Join("quick", "normal")
	if err != nil {
		t.Fatalf("Join normal: %v", err)
	}
	debugClient.SetDebug(true)
	t.Cleanup(func() {
		hub.Leave(debugClient)
		hub.Leave(normalClient)
		waitRoomsGone(t, hub)
	})

	debugCount, normalCount := 0, 0
	end := time.Now().Add(700 * time.Millisecond)
	for time.Now().Before(end) {
		select {
		case msg := <-debugClient.Messages():
			if msg.Binary && len(msg.Data) > 0 && msg.Data[0] == proto.OpDebugMetrics {
				if _, err := proto.DecodeDebugMetrics(msg.Data); err != nil {
					t.Fatalf("DecodeDebugMetrics: %v", err)
				}
				debugCount++
			}
		case msg := <-normalClient.Messages():
			if msg.Binary && len(msg.Data) > 0 && msg.Data[0] == proto.OpDebugMetrics {
				normalCount++
			}
		case <-time.After(10 * time.Millisecond):
		}
	}
	if debugCount == 0 {
		t.Fatal("debug-subscribed client received no debug metrics in 700ms")
	}
	if normalCount != 0 {
		t.Fatalf("unsubscribed client received %d debug metrics, want 0", normalCount)
	}
}

func TestWebSocketInputAndSnapshot(t *testing.T) {
	hub := room.NewHub(room.Config{IdleTTL: 50 * time.Millisecond})
	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer srv.Close()
	t.Cleanup(func() { waitRoomsGone(t, hub) })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/?room=quick&user_id=alice"
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.CloseNow()

	typ, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read room_state: %v", err)
	}
	if typ != websocket.MessageText {
		t.Fatalf("first message type = %v, want text room_state", typ)
	}
	var state struct {
		Op         string `json:"op"`
		RoomCode   string `json:"roomCode"`
		SelfSlot   int    `json:"selfSlot"`
		SelfUserID string `json:"selfUserId"`
		Shrines    []struct {
			X, Y float32
		} `json:"shrines"`
		Constellation struct {
			Stars []json.RawMessage `json:"stars"`
			Edges [][2]int          `json:"edges"`
		} `json:"constellation"`
		Peers []json.RawMessage `json:"peers"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		t.Fatalf("room_state json: %v", err)
	}
	if state.Op != "room_state" || state.RoomCode == "" || state.SelfSlot != 0 || state.SelfUserID != "alice" {
		t.Fatalf("unexpected room_state: %+v", state)
	}
	if len(state.Shrines) != sim.ShrineCount || len(state.Peers) != 1 {
		t.Fatalf("room_state shrines=%d peers=%d, want %d/1", len(state.Shrines), len(state.Peers), sim.ShrineCount)
	}

	input := proto.EncodeInput(nil, proto.Input{TargetX: 1200, TargetY: 800, Flags: proto.InputFlagGliding})
	if err := conn.Write(ctx, websocket.MessageBinary, input); err != nil {
		t.Fatalf("write input: %v", err)
	}

	var snap proto.Snapshot
	for {
		typ, data, err = conn.Read(ctx)
		if err != nil {
			t.Fatalf("read snapshot: %v", err)
		}
		if typ != websocket.MessageBinary || len(data) == 0 || data[0] != proto.OpSnapshot {
			continue
		}
		snap, err = proto.DecodeSnapshot(data)
		if err != nil {
			t.Fatalf("DecodeSnapshot: %v", err)
		}
		break
	}
	if snap.PlayerCount != 1 || snap.BoidCount != sim.BoidCount {
		t.Fatalf("snapshot players=%d boids=%d, want 1/%d", snap.PlayerCount, snap.BoidCount, sim.BoidCount)
	}
	if snap.Players[0].SlotID != 0 {
		t.Fatalf("snapshot player slot = %d, want 0", snap.Players[0].SlotID)
	}

	_ = conn.Close(websocket.StatusNormalClosure, "")
}
