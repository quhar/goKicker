package main

import (
	"flag"
	"log"

	"kucharczyk.im/goKicker/kicker"
)

var (
	path = flag.String("path", "/srv/www/goKicker.db", "Path to bolt databse")
)

func main() {
	flag.Parse()
	log.Fatalf(kicker.Start(*path).Error())
}
