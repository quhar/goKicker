package main

import (
	"flag"
	"log"

	"kucharczyk.im/goKicker/kicker"
)

var (
	path     = flag.String("path", "/srv/www/goKicker.db", "Path to bolt databse")
	portGRPC = flag.Int("port_grpc", 8977, "Port to listen GRPC on")
	portHTTP = flag.Int("port_http", 8976, "Port to listen HTTP on")
)

func main() {
	flag.Parse()
	log.Fatalf(kicker.Start(*path, *portGRPC, *portHTTP).Error())
}
