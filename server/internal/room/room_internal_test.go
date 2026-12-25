package room

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/r3yc0n1c/tideweave/server/internal/proto"
	"github.com/r3yc0n1c/tideweave/server/internal/sim"
)

func TestEventAndConstellationBroadcast(t *testing.T) {
	hub := NewHub(Config{IdleTTL: time.Second})
	r := newRoom(hub, "ABC234", 1, time.Second)
	c := &Client{
		UserID:   "u",
		Slot:     0,
		RoomCode: r.code,
		room:     r,
		out:      make(chan Message, outboundBufferCap),
	}
	clients := map[int]*Client{0: c}

	r.world.Players[0] = sim.Player{
		Pos:    sim.Vec2{X: 1200, Y: 800},
		Target: sim.Vec2{X: 1200, Y: 800},
		Active: true,
	}
	r.world.Shrines[0].Progress = sim.ShrineMaxProgress - 0.01
	r.world.Boids[0].Pos = r.world.Shrines[0].Pos
	r.world.Boids[0].Vel = sim.Vec2{}

	var pending [sim.MaxPlayers]bool
	r.stepAndBroadcast(clients, &pending, 1)
	close(c.out)

	var sawEvent, sawConstellation, sawSnapshot bool
	for msg := range c.out {
		if msg.Binary {
			if len(msg.Data) == 0 {
				t.Fatal("empty binary frame")
			}
			switch msg.Data[0] {
			case proto.OpSnapshot:
				sawSnapshot = true
			case proto.OpEvent:
				ev, err := proto.DecodeEvent(msg.Data)
				if err != nil {
					t.Fatalf("DecodeEvent: %v", err)
				}
				if ev.Type == sim.EventShrineBloom {
					sawEvent = true
				}
			}
			continue
		}
		var m constellationMessage
		if err := json.Unmarshal(msg.Data, &m); err != nil {
			t.Fatalf("constellation json: %v", err)
		}
		if m.Op == "constellation_update" && len(m.Stars) > 0 {
			sawConstellation = true
		}
	}
	if !sawEvent {
		t.Fatal("missing 0x03 SHRINE_BLOOM event frame")
	}
	if !sawConstellation {
		t.Fatal("missing constellation_update frame")
	}
	if !sawSnapshot {
		t.Fatal("missing 0x02 snapshot frame")
	}
	if r.world.ConstellationDirty {
		t.Fatal("ConstellationDirty not cleared after broadcast")
	}
}
