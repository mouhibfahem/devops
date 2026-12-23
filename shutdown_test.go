package main

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServeUntilWaitsForRequestsInProgress(t *testing.T) {
	captureLogs(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	started := make(chan struct{})
	server := &http.Server{Addr: addr, ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(300 * time.Millisecond) // a slow request still running when SIGTERM arrives
		w.WriteHeader(http.StatusOK)
	})}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serveUntil(ctx, server) }()

	status := make(chan int, 1)
	go func() {
		for i := 0; i < 50; i++ { // wait for the listener to be up
			if resp, err := http.Get("http://" + addr); err == nil {
				resp.Body.Close()
				status <- resp.StatusCode
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		status <- 0
	}()
	<-started
	cancel() // same effect as SIGTERM
	if code := <-status; code != http.StatusOK {
		t.Fatalf("request in progress was cut: got status %d", code)
	}
	if err := <-done; err != nil {
		t.Fatalf("expected a clean shutdown, got %v", err)
	}
}

func TestServeUntilReportsStartupErrors(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	server := &http.Server{Addr: ln.Addr().String(), ReadHeaderTimeout: time.Second}
	if err := serveUntil(context.Background(), server); err == nil {
		t.Fatal("expected an error when the port is already in use")
	}
}
