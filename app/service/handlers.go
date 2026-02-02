package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	echov1 "github.com/drognisep/grpc-deb-base/foundation/proto/com/example/echo/v1"
	"github.com/drognisep/grpc-deb-base/foundation/proto/com/example/echo/v1/echov1connect"
)

func setupHandlers(log *slog.Logger, mux *http.ServeMux) {
	log = log.WithGroup("echo-service")
	pattern, handler := echov1connect.NewEchoServiceHandler(&echoService{log: log})
	mux.Handle(pattern, handler)
}

// Ensure compile time implementation of the service interface.
var _ echov1connect.EchoServiceHandler = (*echoService)(nil)

type echoService struct {
	log *slog.Logger
}

func (e *echoService) Echo(ctx context.Context, request *echov1.EchoRequest) (*echov1.EchoResponse, error) {
	defer debugTimer(e.log, "echo")()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return &echov1.EchoResponse{
		Response: request.Request,
	}, nil
}

func debugTimer(log *slog.Logger, operation string) func() {
	start := time.Now()
	log.Debug("Started "+operation, "start-time", start)
	return func() {
		log.Debug("Finished "+operation, "time-taken", time.Since(start))
	}
}
