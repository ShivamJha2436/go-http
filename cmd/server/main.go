package main

import (
	"log"

	"github.com/ShivamJha2436/go-http/internal/server"
)

func main() {
	router := server.NewRouter()
	router.Handle("/", server.HelloHandler)

	srv := server.NewServer(":8080", router)
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
