package main

import (
	"flag"
	"log"
	"os"

	"kucharczyk.im/goKicker/kicker"
)

var (
	path     = flag.String("path", "/srv/www/goKicker.db", "Path to bolt databse")
	portGRPC = flag.Int("port_grpc", 8977, "Port to listen GRPC on")
	portHTTP = flag.Int("port_http", 8976, "Port to listen HTTP on")
	fstore   = flag.Bool("firestore", false, "Whether to use firestore DB")
)

func main() {
	flag.Parse()
	port := os.Getenv("PORT")
	if port != "" {
		flag.Set("port_http", port)
	}
	log.Fatalf(kicker.Start(*path, *portGRPC, *portHTTP, *fstore).Error())
}
