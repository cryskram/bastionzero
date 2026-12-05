package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestInsertLatestAndPrune(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	old := Check{MonitorID: "web", CheckedAt: time.Now().Add(-48 * time.Hour), Up: false}
	recent := Check{MonitorID: "web", CheckedAt: time.Now(), Up: true, StatusCode: 200, LatencyMS: 42}
	for _, c := range []Check{old, recent} {
		if err := s.Insert(ctx, c); err != nil {
			t.Fatal(err)
		}
	}

	latest, err := s.Latest(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := latest["web"]; !got.Up || got.StatusCode != 200 {
		t.Fatalf("latest check = %+v, want the recent successful one", got)
	}

	n, err := s.Prune(ctx, time.Now().Add(-24*time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("Prune() = %d, %v; want 1, nil", n, err)
	}
}
