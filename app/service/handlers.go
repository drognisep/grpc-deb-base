package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	echov1 "github.com/drognisep/grpc-deb-base/foundation/proto/com/example/echo/v1"
	"google.golang.org/grpc"
)

type echoServer struct {
	echov1.UnimplementedEchoServiceServer
	log *slog.Logger
}

func (s *echoServer) Echo(ctx context.Context, req *echov1.EchoRequest) (*echov1.EchoResponse, error) {
	defer debugTimer(s.log, "echo")()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return &echov1.EchoResponse{
		Response: req.Request,
	}, nil
}

func setupHandlers(log *slog.Logger, mux *http.ServeMux) {
	log = log.WithGroup("echo-service")
	srv := grpc.NewServer()
	echov1.RegisterEchoServiceServer(srv, &echoServer{log: log})
	mux.Handle("/", srv)
	mux.HandleFunc("GET /status", statusHandler)
}

func debugTimer(log *slog.Logger, operation string) func() {
	start := time.Now()
	log.Debug("Started "+operation, "start-time", start)
	return func() {
		log.Debug("Finished "+operation, "time-taken", time.Since(start))
	}
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte(`{"status":"OK"}`))
}
