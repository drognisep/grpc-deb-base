package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	shutdownTimeout = 10 * time.Second
)

func serveCtx(ctx context.Context, conf *ServiceConfig, srv *http.Server, log *slog.Logger) error {
	log = log.WithGroup("server")
	srvErr := make(chan error)
	go func() {
		// Start in a separate goroutine to allow for graceful shutdown
		defer close(srvErr)
		log := log.With("start-time", time.Now())
		log.Info("Starting server")
		var err error
		if conf.TLSEnabled() {
			err = srv.ListenAndServeTLS(conf.TLS.ServerKeyFile, conf.TLS.ServerKeyFile)
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				log.Error("Listen error", "error", err, "stop-time", time.Now())
				srvErr <- err
			}
		}
	}()

	// Wait for signal or feedback from the server.
	select {
	case <-ctx.Done():
		// Got a signal to stop the server
		timeout, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		// Wait for graceful shutdown
		log = log.With("signal-time", time.Now(), "timeout", shutdownTimeout.String())
		log.Info("Stopping server in response to context cancellation")
		if err := srv.Shutdown(timeout); err != nil {
			log.Error("failed to shutdown gracefully", "error", err)
			return fmt.Errorf("failed to close listeners or hit shutdown timeout: %w", err)
		}
	case err := <-srvErr:
		// Server wasn't able to start up, return the error with context
		if err != nil {
			return fmt.Errorf("failed to start server: %w", err)
		}
	}
	return nil
}
