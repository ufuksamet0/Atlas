package main

import (
	"log"
	"net/http"

	"atlas/api/internal/config"
	"atlas/api/internal/deploy"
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
	s.EnsurePKI()
	if cfg.TLSAddr != "" {
		go func() {
			srv := &http.Server{Addr: cfg.TLSAddr, Handler: s.Routes(), TLSConfig: s.TLSConfig()}
			log.Printf("atlas mTLS agent plane on %s", cfg.TLSAddr)
			// cert/key empty: Certificates come from TLSConfig.
			if err := srv.ListenAndServeTLS("", ""); err != nil {
				log.Printf("tls listener: %v", err)
			}
		}()
	}
	log.Printf("atlas listening on %s (anon=%v db=%v tls=%v docker=%s)", cfg.Addr, cfg.AllowAnon, cfg.DatabaseURL != "", cfg.TLSAddr != "", deploy.DockerStatus())
	if err := http.ListenAndServe(cfg.Addr, s.Routes()); err != nil {
		log.Fatal(err)
	}
}
