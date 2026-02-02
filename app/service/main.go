package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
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
	logFile, err := os.OpenFile(conf.LogFile, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil {
		panic(fmt.Sprintf("failed to open log file '%s': %v", logPath, err))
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
	srv := &http.Server{
		Addr:              conf.ListenAddr,
		Handler:           mux,
		ReadHeaderTimeout: time.Second,
	}
	return serveCtx(ctx, srv, log)
}
