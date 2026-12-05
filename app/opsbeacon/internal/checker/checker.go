package checker

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/cryskram/bastionzero/internal/config"
	"github.com/cryskram/bastionzero/internal/store"
)

type Checker struct {
	monitors []config.Monitor
	store    *store.Store
	logger   *slog.Logger
	client   *http.Client
}

func New(monitors []config.Monitor, db *store.Store, logger *slog.Logger) *Checker {
	return &Checker{monitors: monitors, store: db, logger: logger, client: &http.Client{}}
}

// Run starts one goroutine per enabled monitor; a monitor never overlaps its own checks.
func (c *Checker) Run(ctx context.Context) {
	for _, m := range c.monitors {
		if m.Enabled {
			go c.loop(ctx, m)
		}
	}
	go c.pruneDaily(ctx)
}

func (c *Checker) loop(ctx context.Context, m config.Monitor) {
	interval, _ := time.ParseDuration(m.Interval) // already validated by config.Load
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		c.check(ctx, m)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *Checker) check(parent context.Context, m config.Monitor) {
	timeout, _ := time.ParseDuration(m.Timeout)
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	started := time.Now()
	result := store.Check{MonitorID: m.ID, CheckedAt: started.UTC()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.URL, nil)
	if err == nil {
		req.Header.Set("User-Agent", "OpsBeacon/1.0")
		var resp *http.Response
		if resp, err = c.client.Do(req); err == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 32<<10))
			resp.Body.Close()
			result.StatusCode = resp.StatusCode
			result.Up = resp.StatusCode >= 200 && resp.StatusCode < 400
			if !result.Up {
				result.Error = fmt.Sprintf("unexpected HTTP status %d", resp.StatusCode)
			}
		}
	}
	if err != nil {
		result.Error = truncate(err.Error(), 300)
	}
	result.LatencyMS = time.Since(started).Milliseconds()

	if err := c.store.Insert(parent, result); err != nil {
		c.logger.Error("persist check", "monitor_id", m.ID, "error", err)
		return
	}
	c.logger.Info("check complete", "monitor_id", m.ID, "up", result.Up,
		"status_code", result.StatusCode, "latency_ms", result.LatencyMS)
}

func (c *Checker) pruneDaily(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n, err := c.store.Prune(ctx, time.Now().Add(-7*24*time.Hour))
			c.logger.Info("pruned old checks", "rows", n, "error", err)
		}
	}
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
