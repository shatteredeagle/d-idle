package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// The dashboard comes up after a delay: the browser must not be opened before the first answer. (Real server on
// a real port that starts listening 400 ms late; the clock is the real one, the bound is far above the delay.)
func TestOpenWaitsForServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	var upAt, openedAt atomic.Int64
	var opened atomic.Bool
	d := deps{Open: func(string) { openedAt.Store(time.Now().UnixNano()); opened.Store(true) }}
	d.Poll = func() <-chan time.Time { return time.After(20 * time.Millisecond) }
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })}
	go func() {
		time.Sleep(400 * time.Millisecond)
		l, err := net.Listen("tcp", addr)
		if err != nil {
			return
		}
		upAt.Store(time.Now().UnixNano())
		_ = srv.Serve(l)
	}()
	defer srv.Close()
	ok := d.openWhenUp(context.Background(), "http://"+addr, "http://"+addr+"/watch?t=x", d.poll)
	if !ok || !opened.Load() {
		t.Fatalf("ok %v opened %v", ok, opened.Load())
	}
	if openedAt.Load() < upAt.Load() {
		t.Errorf("opened %v before the server answered", time.Duration(upAt.Load()-openedAt.Load()))
	}
}

// After the bound the page opens anyway and the result says it timed out; a cancelled context never opens.
func TestOpenWaitBound(t *testing.T) {
	clk := time.Now()
	d := deps{Now: func() time.Time { clk = clk.Add(40 * time.Second); return clk }, Up: func(context.Context, string) bool { return false }}
	d.Poll = func() <-chan time.Time { return time.After(time.Millisecond) }
	n := 0
	d.Open = func(string) { n++ }
	if d.openWhenUp(context.Background(), "http://x", "http://x/watch", d.poll) || n != 1 {
		t.Errorf("timeout: opens %d", n)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	n = 0
	d.Now = nil
	if d.openWhenUp(ctx, "http://x", "http://x/watch", d.poll) || n != 0 {
		t.Errorf("cancelled: opens %d", n)
	}
}

// Token file present but the server not listening yet (the observed case): announce opens only after Up says yes.
func TestAnnounceOpensAfterUp(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	tf := filepath.Join(t.TempDir(), "watch.token")
	if err := os.WriteFile(tf, []byte("TOK0123456789abcdef\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	probes := 0
	opened := -1
	d.Up = func(context.Context, string) bool { probes++; return probes > 3 }
	d.Open = func(string) { opened = probes }
	d.Tick = fast
	announce(context.Background(), d, Plan{Dashboard: "http://127.0.0.1:9", TokenFile: tf}, Settings{}, true)
	if opened != 4 {
		t.Errorf("opened after %d probes, want 4 (first answer)", opened)
	}
}

func TestDashboardUpReal(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	if !dashboardUp(context.Background(), s.URL) {
		t.Error("a 404 is an answer")
	}
	s.Close()
	if dashboardUp(context.Background(), s.URL) {
		t.Error("closed server answered")
	}
}

// The menu row and the activate action stay off while the launcher is still starting.
func TestTrayOpenOffWhileStarting(t *testing.T) {
	m := buildModel(Status{Running: true, Level: lvStarting}, "linux", autostartInfo{})
	for _, it := range m.Items {
		if it.ID == mOpen && it.Enabled {
			t.Error("Open the dashboard enabled while starting")
		}
	}
	if m.Activate != nil {
		t.Error("activate set while starting")
	}
}
