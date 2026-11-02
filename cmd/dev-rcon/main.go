// Development fixture only. Not included in the production image.
package main

import (
	"github.com/Sledro/hllrcon/internal/testsupport"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	address := os.Getenv("DEV_RCON_LISTEN")
	if address == "" {
		address = "127.0.0.1:17789"
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	server := testsupport.NewGameServer(listener)
	server.SetDemo()
	defer server.Close()
	log.Printf("[DEMO] Test RCON on %s; no real game server is used", address)
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGTERM, syscall.SIGINT)
	<-done
}
