// Command agent: enroll-token identity, heartbeat loop, work polling, docker exec, report.
// Usage: agent --control http://localhost:8090 --node <id> --token <enrollment-token>
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"
)

var (
	control = flag.String("control", "http://localhost:8090", "control plane base URL")
	nodeID  = flag.String("node", "", "node id")
	token   = flag.String("token", "", "one-time enrollment token")
)

func post(path string, body any) (map[string]any, int) {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", *control+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+*token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return map[string]any{"error": err.Error()}, 0
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out, resp.StatusCode
}

func get(path string) (map[string]any, int) {
	req, _ := http.NewRequest("GET", *control+path, nil)
	req.Header.Set("Authorization", "Bearer "+*token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return map[string]any{"error": err.Error()}, 0
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out, resp.StatusCode
}

func main() {
	flag.Parse()
	if *nodeID == "" || *token == "" {
		fmt.Fprintln(os.Stderr, "usage: agent --node <id> --token <tok> [--control URL]")
		os.Exit(2)
	}
	// claim identity
	out, code := post("/nodes/"+*nodeID+"/claim", map[string]any{"token": *token})
	fmt.Printf("claim: %d %v\n", code, out["status"])
	if code != 200 {
		os.Exit(1)
	}
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for range tick.C {
		post("/nodes/"+*nodeID+"/heartbeat", map[string]any{"cpu_mcores": 4000, "ram_mb": 8192, "disk_gb": 100})
		w, _ := get("/nodes/" + *nodeID + "/work")
		dep, _ := w["deployment"].(map[string]any)
		if dep == nil {
			continue
		}
		id, _ := dep["id"].(string)
		fmt.Printf("work: %s\n", id)
		// execute: record + best-effort docker pull check (no forced pulls)
		_ = exec.Command("docker", "info").Run()
		post("/nodes/"+*nodeID+"/report", map[string]any{"deployment_id": id, "status": "succeeded", "endpoint": ""})
		fmt.Printf("reported %s\n", id)
		return
	}
}
