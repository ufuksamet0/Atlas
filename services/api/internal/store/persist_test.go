package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestLoadRebuildsReservations proves a restarted server recomputes capacity
// reservations from live deployments instead of reporting every node as empty.
// Requires TEST_DATABASE_URL (skipped otherwise, never silently "passing").
func TestLoadRebuildsReservations(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set: reservation rebuild needs a real Postgres")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	node := "node_resv_test"
	live := "dep_resv_live"
	dead := "dep_resv_superseded"
	for _, q := range []string{
		`DELETE FROM deployments WHERE id IN ($1,$2)`,
	} {
		if _, err := pool.Exec(ctx, q, live, dead); err != nil {
			t.Fatalf("cleanup: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO deployments(id,env_id,digest,node_id,status,failure,created_at)
		VALUES($1,'env_x','sha256:a',$2,'succeeded','',now()),($3,'env_x','sha256:b',$2,'superseded','',now())`,
		live, node, dead); err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM deployments WHERE id IN ($1,$2)`, live, dead)
	})

	m := NewMemory()
	if err := LoadFromPostgres(m, url); err != nil {
		t.Fatalf("load: %v", err)
	}
	got := m.Resv[node]
	if got[0] != SlotCPU || got[1] != SlotRAM {
		t.Fatalf("reserved for %s = %v, want [%d %d] (only the live release counts)", node, got, SlotCPU, SlotRAM)
	}
}
