package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/LongMorse/LongMorse-Text/internal/plugin"
)

func main() {
	defaultListen := os.Getenv("LONGMORSE_TEXT_LISTEN_ADDR")
	if defaultListen == "" {
		defaultListen = ":8081"
	}

	listenAddr := flag.String("listen", defaultListen, "HTTP listen address")
	flag.Parse()

	srv := &http.Server{
		Addr:              *listenAddr,
		Handler:           plugin.NewServer(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown error: %v", err)
		}
	}()

	log.Printf("longmorse-text listening on %s", *listenAddr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("listen error: %v", err)
	}
}
