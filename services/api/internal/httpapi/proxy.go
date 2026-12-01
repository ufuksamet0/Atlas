package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Confirm a configured proxy has loaded the new service before retiring the old slot.
func (s *Server) confirmProxy(ctx context.Context, envID, endpoint string) bool {
	base := os.Getenv("TRAEFIK_API_URL")
	if base == "" {
		return true
	}
	routed := false
	for _, route := range s.Store.Routes {
		if domain, ok := s.Store.Domains[route.DomainID]; ok && domain.Verified && route.EnvID == envID {
			routed = true
			break
		}
	}
	if !routed {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 2 * time.Second}
	for {
		req, requestErr := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(base, "/")+"/api/http/services/"+url.PathEscape("svc-"+envID+"@file"), nil)
		if requestErr != nil {
			return false
		}
		response, err := client.Do(req)
		if err == nil {
			var state struct {
				Status       string `json:"status"`
				LoadBalancer struct {
					Servers []struct {
						URL string `json:"url"`
					} `json:"servers"`
				} `json:"loadBalancer"`
			}
			decodeErr := json.NewDecoder(http.MaxBytesReader(nil, response.Body, 1<<20)).Decode(&state)
			response.Body.Close()
			if response.StatusCode == 200 && decodeErr == nil && state.Status == "enabled" {
				for _, server := range state.LoadBalancer.Servers {
					if server.URL == endpoint {
						return true
					}
				}
			}
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(150 * time.Millisecond):
		}
	}
}
