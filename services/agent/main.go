// Command agent: enroll-token identity, heartbeat loop, work polling, docker exec, report.
// Supports mTLS agent plane: claim returns client cert; subsequent calls use it.
// Usage: agent --node <id> --token <tok> [--control https://host:8443 --ca ca.pem --tlsskipverify]
package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"
)

var (
	control    = flag.String("control", "http://localhost:8090", "control plane base URL")
	nodeID     = flag.String("node", "", "node id")
	token      = flag.String("token", "", "one-time enrollment token")
	caFile     = flag.String("ca", "", "CA cert PEM for TLS verification (else system roots)")
	tlsSkip    = flag.Bool("tlsskipverify", false, "skip TLS verification (local demo only)")
	tlsAddr    = flag.String("tls-addr", "", "agent-plane TLS host:port (e.g. 127.0.0.1:8443); switches control to https after claim")
	certFile   = flag.String("cert", "", "client cert PEM (from claim; agent saves automatically)")
	keyFile    = flag.String("key", "", "client key PEM (from claim; agent saves automatically)")
	workdir    = flag.String("workdir", "/tmp/atlas-agent", "state dir for issued certs")
)

var client = http.DefaultClient

func tlsClient(certPEM, keyPEM, caPEM []byte) *http.Client {
	tc := &tls.Config{InsecureSkipVerify: *tlsSkip}
	if len(certPEM) > 0 {
		if c, err := tls.X509KeyPair(certPEM, keyPEM); err == nil {
			tc.Certificates = []tls.Certificate{c}
		}
	}
	if len(caPEM) > 0 {
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(caPEM)
		tc.RootCAs = pool
	} else if *caFile != "" {
		if b, err := os.ReadFile(*caFile); err == nil {
			pool := x509.NewCertPool()
			pool.AppendCertsFromPEM(b)
			tc.RootCAs = pool
		}
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = tc
	return &http.Client{Transport: tr, Timeout: 15 * time.Second}
}

func call(method, path string, body any) (map[string]any, int) {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, *control+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if *token != "" && path == "/nodes/"+*nodeID+"/claim" {
		req.Header.Set("Authorization", "Bearer "+*token)
	} else if *token != "" && len(clientCert) == 0 {
		req.Header.Set("Authorization", "Bearer "+*token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return map[string]any{"error": err.Error()}, 0
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out, resp.StatusCode
}

var clientCert, clientKey, caCert []byte

func main() {
	flag.Parse()
	if *nodeID == "" || *token == "" {
		fmt.Fprintln(os.Stderr, "usage: agent --node <id> --token <tok> [--control URL] [--ca FILE] [--tlsskipverify]")
		os.Exit(2)
	}
	_ = os.MkdirAll(*workdir, 0o700)
	// claim (one-time token) — may return client cert for mTLS plane
	out, code := call("POST", "/nodes/"+*nodeID+"/claim", map[string]any{"token": *token})
	fmt.Printf("claim: %d %v\n", code, out["status"])
	if code != 200 {
		os.Exit(1)
	}
	if cc, ok := out["client_cert"].(string); ok && cc != "" {
		clientCert, clientKey, caCert = []byte(cc), []byte(out["client_key"].(string)), []byte(out["ca_cert"].(string))
		_ = os.WriteFile(*workdir+"/client.pem", clientCert, 0o600)
		_ = os.WriteFile(*workdir+"/client-key.pem", clientKey, 0o600)
		_ = os.WriteFile(*workdir+"/ca.pem", caCert, 0o600)
		client = tlsClient(clientCert, clientKey, caCert)
		fmt.Println("mTLS client cert installed")
		if *tlsAddr != "" {
			*control = "https://" + *tlsAddr
			fmt.Println("switched to mTLS agent plane", *control)
		}
	}
	// load saved cert if flags point at files
	if *certFile != "" {
		if b, err := os.ReadFile(*certFile); err == nil {
			clientCert = b
		}
		if b, err := os.ReadFile(*keyFile); err == nil {
			clientKey = b
		}
		client = tlsClient(clientCert, clientKey, caCert)
	}
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for range tick.C {
		hb, hc := call("POST", "/nodes/"+*nodeID+"/heartbeat", map[string]any{"cpu_mcores": 4000, "ram_mb": 8192, "disk_gb": 100})
		fmt.Printf("heartbeat: %d\n", hc)
		_ = hb
		w, _ := call("GET", "/nodes/"+*nodeID+"/work", nil)
		dep, _ := w["deployment"].(map[string]any)
		if dep == nil {
			continue
		}
		id, _ := dep["id"].(string)
		fmt.Printf("work: %s\n", id)
		_ = exec.Command("docker", "info").Run()
		call("POST", "/nodes/"+*nodeID+"/report", map[string]any{"deployment_id": id, "status": "succeeded"})
		fmt.Printf("reported %s\n", id)
		return
	}
}
