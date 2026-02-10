package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	echov1 "github.com/drognisep/grpc-deb-base/foundation/proto/com/example/echo/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	plainHttp   = "http://"
	secureHttps = "https://"
	target      = "localhost:8080"
	maxRequests = 10
)

var (
	useTls = flag.Bool("use-tls", false, "Specifies that TLS should be used")
)

func main() {
	flag.Parse()
	servicePreflight()
	var opts []grpc.DialOption
	if !*useTls {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	conn, err := grpc.NewClient(target, opts...)
	if err != nil {
		panic(err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, conn); err != nil {
		fmt.Println("Error running conn:", err)
		panic(err)
	}
}

func servicePreflight() {
	protocol := plainHttp
	if *useTls {
		protocol = secureHttps
	}
	resp, err := http.Get(protocol + target + "/status")
	if err != nil {
		panic(fmt.Sprintf("Failed to call service status endpoint: %v\n", err))
	}
	func() {
		defer func() {
			_ = resp.Close
		}()
		if resp.StatusCode != http.StatusOK {
			panic(fmt.Sprintf("Unexpected status code received from status endpoint: %d\n", resp.StatusCode))
		}
	}()
	fmt.Println("Service is up and available")
}

func run(ctx context.Context, conn *grpc.ClientConn) error {
	client := echov1.NewEchoServiceClient(conn)
	for i := range maxRequests {
		if i > 0 {
			time.Sleep(time.Second)
		}
		if err := ctx.Err(); err != nil {
			return ctx.Err()
		}
		resp, err := client.Echo(ctx, &echov1.EchoRequest{
			Request: &echov1.Echo{
				Message: "Hello from the client!",
			},
		})
		if err != nil {
			return err
		}
		fmt.Println("Received response from server:", resp)
	}
	fmt.Println("Done sending requests")
	return nil
}
