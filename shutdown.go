// Graceful shutdown: on SIGTERM (sent by Kubernetes when it stops a pod) or Ctrl+C, stop
// accepting connections, let requests in progress finish and flush the last traces.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// shutdownTimeout stays below Kubernetes' default terminationGracePeriodSeconds (30s).
const shutdownTimeout = 10 * time.Second

func run(server *http.Server) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := serveUntil(ctx, server); err != nil {
		slog.Error("server stopped with an error", "error", err)
		os.Exit(1)
	}
}

// serveUntil serves until ctx is cancelled, then shuts the server and the tracer down.
func serveUntil(ctx context.Context, server *http.Server) error {
	errc := make(chan error, 1)
	go func() { errc <- server.ListenAndServe() }()
	select {
	case err := <-errc:
		return err // could not start (e.g. port already in use)
	case <-ctx.Done():
	}
	slog.Info("shutting down", "timeout", shutdownTimeout.String())
	sctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := server.Shutdown(sctx)
	if tp, ok := otel.GetTracerProvider().(*sdktrace.TracerProvider); ok {
		err = errors.Join(err, tp.Shutdown(sctx))
	}
	return err
}
