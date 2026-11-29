package httpapi

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMutualTLS(t *testing.T) {
	ensurePKI(t.TempDir())
	s := newTest()
	s.Cfg.TLSAddr = "test:1" // enable agent-plane cert gating (TLS itself from httptest)
	// bootstrap + enroll over plain HTTP
	rq := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"o"}`)))
	rp := httptest.NewRecorder()
	s.Routes().ServeHTTP(rp, rq)
	var kr struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(rp.Body).Decode(&kr)
	mk := func(path, key, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, bytes.NewReader([]byte(body)))
		if key != "" {
			r.Header.Set("X-API-Key", key)
		}
		rr := httptest.NewRecorder()
		s.Routes().ServeHTTP(rr, r)
		return rr
	}
	en := mk("/nodes/enroll", kr.APIKey, `{"name":"mtls"}`)
	var enr struct {
		Node struct {
			ID string `json:"id"`
		} `json:"node"`
		EnrollmentToken string `json:"enrollment_token"`
	}
	_ = json.NewDecoder(en.Body).Decode(&enr)
	cl := mk("/nodes/"+enr.Node.ID+"/claim", "", `{"token":"`+enr.EnrollmentToken+`"}`)
	var cld struct {
		ClientCert string `json:"client_cert"`
		ClientKey  string `json:"client_key"`
		CACert     string `json:"ca_cert"`
	}
	_ = json.NewDecoder(cl.Body).Decode(&cld)
	if cld.ClientCert == "" || cld.ClientKey == "" {
		t.Fatalf("no client cert issued: %s", cl.Body.String())
	}

	// TLS server requiring client certs
	ts := httptest.NewUnstartedServer(s.Routes())
	ts.TLS = s.TLSConfig()
	ts.StartTLS()
	defer ts.Close()

	withCert := func(certPEM, keyPEM []byte) *http.Client {
		tr := ts.Client().Transport.(*http.Transport).Clone()
		if len(certPEM) > 0 {
			c, err := tls.X509KeyPair(certPEM, keyPEM)
			if err != nil {
				t.Fatal(err)
			}
			pool := x509.NewCertPool()
			pool.AppendCertsFromPEM([]byte(cld.CACert))
			tr.TLSClientConfig = &tls.Config{Certificates: []tls.Certificate{c}, RootCAs: pool}
		}
		return &http.Client{Transport: tr}
	}

	// valid client cert, no token → 200 via mTLS identity
	hb, err := withCert([]byte(cld.ClientCert), []byte(cld.ClientKey)).Post(ts.URL+"/nodes/"+enr.Node.ID+"/heartbeat", "application/json", bytes.NewReader([]byte(`{}`)))
	if err != nil {
		t.Fatalf("mtls heartbeat: %v", err)
	}
	hb.Body.Close()
	if hb.StatusCode != 200 {
		t.Fatalf("mtls heartbeat got %d, want 200", hb.StatusCode)
	}

	// no client cert → TLS handshake must fail
	_, err = withCert(nil, nil).Post(ts.URL+"/nodes/"+enr.Node.ID+"/heartbeat", "application/json", bytes.NewReader([]byte(`{}`)))
	if err == nil {
		t.Fatal("expected handshake failure without client cert")
	}

	// wrong-node cert → 403
	en2 := mk("/nodes/enroll", kr.APIKey, `{"name":"other"}`)
	var enr2 struct {
		Node struct {
			ID string `json:"id"`
		} `json:"node"`
		EnrollmentToken string `json:"enrollment_token"`
	}
	_ = json.NewDecoder(en2.Body).Decode(&enr2)
	cl2 := mk("/nodes/"+enr2.Node.ID+"/claim", "", `{"token":"`+enr2.EnrollmentToken+`"}`)
	var cld2 struct {
		ClientCert string `json:"client_cert"`
		ClientKey  string `json:"client_key"`
	}
	_ = json.NewDecoder(cl2.Body).Decode(&cld2)
	bad, err := withCert([]byte(cld2.ClientCert), []byte(cld2.ClientKey)).Post(ts.URL+"/nodes/"+enr.Node.ID+"/heartbeat", "application/json", bytes.NewReader([]byte(`{}`)))
	if err != nil {
		t.Fatalf("wrong-node request failed at TLS: %v", err)
	}
	bad.Body.Close()
	if bad.StatusCode != 403 {
		t.Fatalf("wrong-node cert should be 403, got %d", bad.StatusCode)
	}
}
