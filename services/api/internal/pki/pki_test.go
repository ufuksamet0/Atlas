package pki

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func TestCAAndNode(t *testing.T) {
	dir := t.TempDir()
	caC, caK, err := EnsureCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	cert, key, err := SignNode(caC, caK, "node-1")
	if err != nil {
		t.Fatal(err)
	}
	// chain verifies to CA
	cb, _ := pem.Decode(cert)
	leaf, err := x509.ParseCertificate(cb.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(caC)
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: pool, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Fatalf("chain: %v", err)
	}
	if leaf.Subject.CommonName != "node-1" {
		t.Fatal("CN mismatch")
	}
	// parsable as TLS pair
	if _, err := tls.X509KeyPair(cert, key); err != nil {
		t.Fatal(err)
	}
	// persistence: second EnsureCA loads same CA
	caC2, _, err := EnsureCA(dir)
	if err != nil || string(caC2) != string(caC) {
		t.Fatal("CA not persisted")
	}
}
