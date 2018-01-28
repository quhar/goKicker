package main

import (
	"flag"
	"log"

	"kucharczyk.im/goKicker/kicker"
)

var (
	path   = flag.String("path", "/srv/www/goKicker.db", "Path to bolt databse")
	socket = flag.String("socket", "/tmp/goKicker.sock", "Path to UNIX socket file")
)

func main() {
	flag.Parse()
	log.Fatalf(kicker.Start(*path, *socket).Error())
}
