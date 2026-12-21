package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jimitchavdadev/coldchain/backend/internal/api"
	"github.com/jimitchavdadev/coldchain/backend/internal/store"
)

func main() {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8106"
	}
	stateFile := os.Getenv("COLDCHAIN_STATE_FILE")
	srv := &api.Server{Store: store.NewSeededStore(stateFile)}
	httpSrv := &http.Server{
		Addr:         ":" + port,
		Handler:      srv.Router(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
	}()

	log.Printf("ColdChain Go API listening on :%s", port)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
