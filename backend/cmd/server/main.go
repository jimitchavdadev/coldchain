package main

import (
	"log"
	"net/http"
	"os"

	"github.com/jimitchavdadev/coldchain/backend/internal/api"
	"github.com/jimitchavdadev/coldchain/backend/internal/store"
)

func main() {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8106"
	}
	srv := &api.Server{Store: store.NewSeededStore()}
	log.Printf("ColdChain Go API listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, srv.Router()))
}
