//go:build darwin || linux

package terminals

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type wsClient struct {
	t    *testing.T
	conn *websocket.Conn
	out  bytes.Buffer
}

func dial(t *testing.T, s *Session) (*wsClient, map[string]any) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(s.Serve))
	t.Cleanup(srv.Close)

	conn, _, err := websocket.Dial(t.Context(), "ws://"+srv.Listener.Addr().String()+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })

	c := &wsClient{t: t, conn: conn}
	hello := c.message()
	kind, snapshot, err := conn.Read(t.Context())
	if err != nil || kind != websocket.MessageBinary {
		t.Fatalf("snapshot: kind %v, err %v", kind, err)
	}
	c.out.Write(snapshot)

	return c, hello
}

func (c *wsClient) message() map[string]any {
	c.t.Helper()
	for {
		ctx, cancel := context.WithTimeout(c.t.Context(), 8*time.Second)
		kind, data, err := c.conn.Read(ctx)
		cancel()
		if err != nil {
			c.t.Fatalf("read: %v (output so far %q)", err, c.out.String())
		}
		if kind == websocket.MessageBinary {
			c.out.Write(data)
			continue
		}
		var msg map[string]any
		if err := json.Unmarshal(data, &msg); err != nil {
			c.t.Fatal(err)
		}
		return msg
	}
}

func (c *wsClient) expect(want string) {
	c.t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for !strings.Contains(c.out.String(), want) {
		ctx, cancel := context.WithDeadline(c.t.Context(), deadline)
		kind, data, err := c.conn.Read(ctx)
		cancel()
		if err != nil {
			c.t.Fatalf("output lacks %q: %v\n%q", want, err, c.out.String())
		}
		if kind == websocket.MessageBinary {
			c.out.Write(data)
		}
	}
}

func (c *wsClient) send(kind websocket.MessageType, data string) {
	c.t.Helper()
	if err := c.conn.Write(c.t.Context(), kind, []byte(data)); err != nil {
		c.t.Fatal(err)
	}
}

func TestSocketCarriesInputAndOutput(t *testing.T) {
	m, _ := testManager(t, shellPath(t, "zsh"))
	s := spawn(t, m, Spec{})
	expectOutput(t, s, "\x1b]133;A")

	c, hello := dial(t, s)
	if hello["t"] != "hello" || hello["alive"] != true || hello["cols"] != float64(DefaultCols) {
		t.Fatalf("hello = %v", hello)
	}
	c.send(websocket.MessageBinary, "echo ws-$((2+3))\r")
	c.expect("ws-5")

	c.send(websocket.MessageText, `{"t":"resize","cols":90,"rows":20}`)
	if msg := c.message(); msg["t"] != "size" || msg["cols"] != float64(90) || msg["rows"] != float64(20) {
		t.Fatalf("size = %v", msg)
	}

	again, _ := dial(t, s)
	if !strings.Contains(again.out.String(), "ws-5") {
		t.Fatalf("reconnect snapshot lacks earlier output: %q", again.out.String())
	}

	c.send(websocket.MessageBinary, "exit 4\r")
	if msg := c.message(); msg["t"] != "exit" || msg["code"] != float64(4) {
		t.Fatalf("exit = %v", msg)
	}
	if _, _, err := c.conn.Read(t.Context()); websocket.CloseStatus(err) != websocket.StatusNormalClosure {
		t.Fatalf("close = %v", err)
	}

	_, hello = dial(t, s)
	if hello["alive"] != false || hello["code"] != float64(4) {
		t.Fatalf("hello after exit = %v", hello)
	}
}
