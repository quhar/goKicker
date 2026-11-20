package main

import (
	"context"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"kucharczyk.im/goKicker/kicker"
)

var (
	path     = flag.String("path", "/srv/www/goKicker.db", "Path to bbolt database")
	httpHost = flag.String("http_host", "", "Host/IP to bind HTTP server on")
	portHTTP = flag.Int("port_http", 8976, "Port to listen HTTP on")
	grpcHost = flag.String("grpc_host", "127.0.0.1", "Host/IP to bind gRPC server on")
	portGRPC = flag.Int("port_grpc", 8977, "Port to listen gRPC on")
)

func main() {
	flag.Parse()
	if port := os.Getenv("PORT"); port != "" {
		if err := flag.Set("port_http", port); err != nil {
			log.Fatalf("invalid PORT env value %q: %v", port, err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := kicker.Config{
		DBPath:   *path,
		HTTPAddr: net.JoinHostPort(*httpHost, strconv.Itoa(*portHTTP)),
		GRPCAddr: net.JoinHostPort(*grpcHost, strconv.Itoa(*portGRPC)),
	}
	if err := kicker.Start(ctx, cfg); err != nil {
		log.Fatal(err)
	}
}
