package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/shivraje/platform/api/internal/app"
	"github.com/shivraje/platform/api/internal/config"
	"github.com/shivraje/platform/api/internal/httpx"
	"github.com/shivraje/platform/api/internal/store"
)

func main() {
	cfg := config.Load()
	st, err := store.Connect(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer st.Close()
	if cfg.Seed {
		if err := app.Seed(st); err != nil {
			log.Fatalf("seed: %v", err)
		}
	}
	engine := httpx.New(cfg, st)
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: engine}
	go func() {
		log.Printf("api listening on :%s driver=%s", cfg.Port, cfg.DBDriver)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	<-ch
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
}
