//go:build darwin || linux

package terminals

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

const (
	pingEvery    = 25 * time.Second
	writeTimeout = 10 * time.Second
	readLimit    = 1 << 20
)

func (s *Session) Serve(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		slog.Warn("terminals: WebSocket upgrade failed", "session", s.ID, "error", err)
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(readLimit)

	c, snapshot, st := s.attach()
	defer s.detach(c)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	hello := map[string]any{"t": "hello", "cols": st.Cols, "rows": st.Rows, "alive": st.Alive, "echo": !st.Password}
	if !st.Alive {
		hello["code"] = st.Code
	}
	if st.Failed != 0 {
		hello["fail"] = st.Failed
	}
	if send(ctx, conn, control(hello)) != nil || send(ctx, conn, frame{data: snapshot}) != nil {
		return
	}
	if !st.Alive {
		conn.Close(websocket.StatusNormalClosure, "exited")
		return
	}

	go s.readClient(ctx, cancel, conn)
	s.writeClient(ctx, conn, c)
}

func (s *Session) writeClient(ctx context.Context, conn *websocket.Conn, c *client) {
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()

	for {
		select {
		case f := <-c.frames:
			if send(ctx, conn, f) != nil {
				return
			}
		case <-c.gone:
			conn.Close(websocket.StatusTryAgainLater, "client too slow")
			return
		case <-s.done:
			for {
				select {
				case f := <-c.frames:
					if send(ctx, conn, f) != nil {
						return
					}
				default:
					conn.Close(websocket.StatusNormalClosure, "exited")
					return
				}
			}
		case <-ping.C:
			pingCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

func (s *Session) readClient(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn) {
	defer cancel()
	defer recoverPanic("socket", s.ID)

	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			if status := websocket.CloseStatus(err); status == -1 && !errors.Is(err, context.Canceled) {
				slog.Debug("terminals: WebSocket read ended", "session", s.ID, "error", err)
			}
			return
		}

		if kind == websocket.MessageBinary {
			if s.Write(ctx, data) != nil {
				return
			}
			continue
		}

		var msg struct {
			T    string `json:"t"`
			Cols int    `json:"cols"`
			Rows int    `json:"rows"`
		}
		if json.Unmarshal(data, &msg) != nil {
			msg.T = ""
		}
		switch msg.T {
		case "resize":
			if err := s.Resize(msg.Cols, msg.Rows); err != nil {
				slog.Warn("terminals: resize failed", "session", s.ID, "cols", msg.Cols, "rows", msg.Rows, "error", err)
			}
		case "ack":
			s.Ack()
		default:
			slog.Warn("terminals: unknown WebSocket message", "session", s.ID)
		}
	}
}

func send(ctx context.Context, conn *websocket.Conn, f frame) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()

	kind := websocket.MessageBinary
	if f.text {
		kind = websocket.MessageText
	}

	return conn.Write(ctx, kind, f.data)
}
