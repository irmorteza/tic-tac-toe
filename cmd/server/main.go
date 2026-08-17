package main

import (
	"flag"
	"log"
	"net"
)

func main() {
	addr := flag.String("addr", ":7000", "address to listen on")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("tic-tac-toe server listening on %s", ln.Addr())

	if err := serve(ln); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
