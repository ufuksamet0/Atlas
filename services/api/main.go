package main

import (
	"log"
	"net/http"

	"atlas/api/internal/config"
	"atlas/api/internal/httpapi"
	"atlas/api/internal/store"
)

func main() {
	cfg := config.FromEnv()
	ms := store.NewMemory()
	if cfg.DatabaseURL != "" {
		if err := store.LoadFromPostgres(ms, cfg.DatabaseURL); err != nil {
			log.Printf("pg load (non-fatal): %v", err)
		} else {
			log.Printf("pg load ok")
		}
	}
	s := httpapi.NewServer(cfg)
	s.Store = ms
	log.Printf("atlas listening on %s (anon=%v db=%v)", cfg.Addr, cfg.AllowAnon, cfg.DatabaseURL != "")
	if err := http.ListenAndServe(cfg.Addr, s.Routes()); err != nil {
		log.Fatal(err)
	}
}
