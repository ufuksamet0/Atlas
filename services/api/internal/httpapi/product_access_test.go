package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestPrivateReadRequiresCredential(t *testing.T) {
	s := newTest()
	s.Cfg.AllowAnon = false
	handler := s.Routes()
	request := httptest.NewRequest("GET", "/projects", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != 401 {
		t.Fatalf("private data leaked: %d", response.Code)
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("POST", "/keys", bytes.NewBufferString(`{"name":"owner","role":"owner"}`)))
	if response.Code != 201 {
		t.Fatalf("bootstrap failed: %d", response.Code)
	}
	var owner struct {
		Key string `json:"api_key"`
	}
	json.Unmarshal(response.Body.Bytes(), &owner)
	request = httptest.NewRequest("GET", "/projects", nil)
	request.Header.Set("X-API-Key", owner.Key)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != 200 {
		t.Fatalf("authorized read failed: %d %s", response.Code, response.Body.String())
	}
}
