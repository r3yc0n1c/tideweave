package room

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/r3yc0n1c/tideweave/server/internal/proto"
)

const (
	wsWriteTimeout = 5 * time.Second
	wsReadLimit    = 64 * 1024
)

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	roomCode := r.URL.Query().Get("room")
	if roomCode == "" {
		roomCode = "quick"
	}
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = fmt.Sprintf("dev-%d", time.Now().UnixNano())
	}

	client, err := h.Join(roomCode, userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrRoomFull):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, ErrRoomNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	var acceptOpts *websocket.AcceptOptions
	if len(h.allowedOrigins) > 0 {
		acceptOpts = &websocket.AcceptOptions{OriginPatterns: h.allowedOrigins}
	}
	conn, err := websocket.Accept(w, r, acceptOpts)
	if err != nil {
		h.Leave(client)
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(wsReadLimit)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		writeLoop(ctx, conn, client)
	}()

	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			break
		}
		switch typ {
		case websocket.MessageBinary:
			in, err := proto.DecodeInput(data)
			if err == nil {
				client.sendInput(in)
			}
		case websocket.MessageText:
			var msg struct {
				Op      string `json:"op"`
				Enabled bool   `json:"enabled"`
			}
			if json.Unmarshal(data, &msg) == nil && msg.Op == "debug_toggle" {
				client.SetDebug(msg.Enabled)
			}
		}
	}

	cancel()
	_ = conn.CloseNow()
	<-writerDone
	h.Leave(client)
}

func writeLoop(ctx context.Context, conn *websocket.Conn, client *Client) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-client.out:
			if !ok {
				return
			}
			typ := websocket.MessageText
			if msg.Binary {
				typ = websocket.MessageBinary
			}
			writeCtx, cancel := context.WithTimeout(ctx, wsWriteTimeout)
			err := conn.Write(writeCtx, typ, msg.Data)
			cancel()
			if err != nil {
				_ = conn.CloseNow()
				return
			}
		}
	}
}
