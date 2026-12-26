package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestFullLimitTableKeepsKnownCallers(t *testing.T) {
	g := &gateway{limits: map[string]limitEntry{}, now: time.Now}
	known := httptest.NewRequest("GET", "/mcp", nil)
	known.RemoteAddr = "192.0.2.1:1"
	g.limited(known, "relay", 240)
	for i := 0; len(g.limits) < 1024; i++ {
		g.limits["x:"+strconv.Itoa(i)] = limitEntry{1, time.Now().Add(time.Minute)}
	}
	if g.limited(known, "relay", 240) {
		t.Fatal("known caller locked out by a full table")
	}
	stranger := httptest.NewRequest("GET", "/mcp", nil)
	stranger.RemoteAddr = "192.0.2.2:1"
	if !g.limited(stranger, "relay", 240) {
		t.Fatal("new caller accepted while the table is full")
	}
}

func TestShutdownWaitsForRequestsInFlight(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		_, _ = io.WriteString(w, "done")
	})}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- serve(ctx, srv, ln, func() {}) }()
	go func() {
		if res, err := http.Get("http://" + ln.Addr().String()); err == nil {
			res.Body.Close()
		}
	}()
	<-started
	cancel()
	select {
	case <-served:
		t.Fatal("serve returned before the request finished")
	case <-time.After(200 * time.Millisecond):
	}
	close(release)
	if err := <-served; err != nil {
		t.Fatal(err)
	}
}
