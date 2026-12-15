package main

import (
	"log"
	"net/http"
	"time"

	"github.com/HisakeyT/go-lab/internal/server"
)

func main() {
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           server.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
