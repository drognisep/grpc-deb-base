package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

const (
	maxPayloadSize = 4 * 1024 * 1024 // 4 MB
)

var (
	gitCommit = "NOCOMMIT"
	gitBranch = "NOBRANCH"
	version   = "NOVERSION"
)

func main() {
	// Set up pre-requisites - like reading config, enabling feature sets, handling signals, etc. - and pass to run.
	conf, err := ReadConfig()
	if err != nil {
		panic(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	logFile, err := os.OpenFile(conf.LogFile, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0640) //nolint:gosec // It's fine if logs are readable by a group.
	if err != nil {
		panic(fmt.Sprintf("failed to open log file '%s': %v", conf.LogFile, err))
	}
	logOut := io.MultiWriter(logFile, os.Stdout)
	log := slog.New(slog.NewTextHandler(logOut, &slog.HandlerOptions{
		Level: conf.SlogLogLevel(),
	}))
	log.Info("Starting service", "commit", gitCommit, "branch", gitBranch, "version", version)
	cleanup := sync.OnceFunc(func() {
		cancel()
		_ = logFile.Close()
	})
	defer cleanup()
	if err := run(ctx, conf, log); err != nil {
		log.Error("Service stopped with error", "error", err)
		cleanup()
		os.Exit(1)
	}
	log.Info("Service fully stopped")
}

func run(ctx context.Context, conf *ServiceConfig, log *slog.Logger) error {
	mux := http.NewServeMux()
	setupHandlers(log, mux)
	var handler http.Handler = mux
	if !conf.TLSEnabled() {
		handler = h2c.NewHandler(mux, &http2.Server{})
	}

	srv := &http.Server{
		Addr:              conf.ListenAddr,
		Handler:           http.MaxBytesHandler(handler, maxPayloadSize),
		ReadHeaderTimeout: time.Second,
	}
	if conf.TLSEnabled() {
		srv.TLSConfig = &tls.Config{ //nolint:gosec // These TLS versions are intended to be allowed for compatibility purposes.
			RootCAs:    conf.TLS.certPool,
			MinVersion: uint16(conf.TLS.tlsMinVersion),
			MaxVersion: uint16(conf.TLS.tlsMaxVersion),
		}
	}
	return serveCtx(ctx, conf, srv, log)
}
