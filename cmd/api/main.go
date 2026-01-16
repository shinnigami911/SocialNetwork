package main

import (
	"SOCIAL/internal/server"
	"log"
)

const version = "0.0.1"

func main() {
	srv, err := server.NewServer()
	if err != nil {
		log.Panic(err)
		return
	}
	mux := srv.Mount()
	log.Fatal(srv.Run(mux))
}
