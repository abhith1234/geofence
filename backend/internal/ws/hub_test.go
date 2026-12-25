package ws

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met in time")
}

func TestPublishReachesAllClients(t *testing.T) {
	hub := NewHub([]string{"*"})
	srv := httptest.NewServer(httptestHandler(hub))
	defer srv.Close()
	url := "ws" + strings.TrimPrefix(srv.URL, "http")

	var conns []*websocket.Conn
	for i := 0; i < 2; i++ {
		c, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		defer c.Close()
		conns = append(conns, c)
	}
	waitFor(t, func() bool { return hub.ClientCount() == 2 })

	hub.Publish([]byte(`{"hello":"world"}`))

	for i, c := range conns {
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, msg, err := c.ReadMessage()
		if err != nil {
			t.Fatalf("client %d read: %v", i, err)
		}
		if string(msg) != `{"hello":"world"}` {
			t.Fatalf("client %d got %q", i, msg)
		}
	}
}

func TestDisconnectRemovesClient(t *testing.T) {
	hub := NewHub([]string{"*"})
	srv := httptest.NewServer(httptestHandler(hub))
	defer srv.Close()
	c, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return hub.ClientCount() == 1 })
	c.Close()
	waitFor(t, func() bool { return hub.ClientCount() == 0 })
}
