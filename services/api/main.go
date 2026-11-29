package main

import (
	"log"
	"net/http"

	"atlas/api/internal/config"
	"atlas/api/internal/httpapi"
)

func main() {
	cfg := config.FromEnv()
	s := httpapi.NewServer(cfg)
	log.Printf("atlas listening on %s (anon=%v db=%v)", cfg.Addr, cfg.AllowAnon, cfg.DatabaseURL != "")
	if err := http.ListenAndServe(cfg.Addr, s.Routes()); err != nil {
		log.Fatal(err)
	}
}
