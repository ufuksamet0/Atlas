package deploy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReadyOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer srv.Close()
	if !Ready(context.Background(), srv.URL, 5*time.Second) {
		t.Fatal("should be ready")
	}
}

func TestReadyFail(t *testing.T) {
	if Ready(context.Background(), "http://127.0.0.1:9", 2*time.Second) {
		t.Fatal("closed port must not be ready")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if Ready(ctx, "http://127.0.0.1:9", 5*time.Second) {
		t.Fatal("cancelled ctx must not be ready")
	}
}
