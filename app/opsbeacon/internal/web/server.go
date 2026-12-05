package web

import (
	"context"
	"embed"
	"encoding/json"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/cryskram/bastionzero/internal/config"
	"github.com/cryskram/bastionzero/internal/store"
)

//go:embed templates/index.html
var templates embed.FS

type Server struct {
	monitors []config.Monitor
	db       *store.Store
	logger   *slog.Logger
	version  string
	tmpl     *template.Template
}

type MonitorView struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	URL        string       `json:"url"`
	Status     string       `json:"status"`
	Uptime24h  float64      `json:"uptime_24h_percent"`
	AvgLatency float64      `json:"average_latency_ms"`
	LastCheck  *store.Check `json:"last_check,omitempty"`
}

func New(monitors []config.Monitor, db *store.Store, logger *slog.Logger, version string) (*Server, error) {
	t, err := template.ParseFS(templates, "templates/index.html")
	if err != nil {
		return nil, err
	}
	return &Server{monitors: monitors, db: db, logger: logger, version: version, tmpl: t}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.dashboard)
	mux.HandleFunc("GET /api/v1/status", s.status)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	mux.HandleFunc("GET /readyz", s.ready)
	return mux
}

func (s *Server) views(ctx context.Context) ([]MonitorView, error) {
	latest, err := s.db.Latest(ctx)
	if err != nil {
		return nil, err
	}
	var views []MonitorView
	for _, m := range s.monitors {
		if !m.Enabled {
			continue
		}
		v := MonitorView{ID: m.ID, Name: m.Name, URL: m.URL, Status: "pending"}
		if c, ok := latest[m.ID]; ok {
			v.LastCheck = &c
			v.Status = map[bool]string{true: "up", false: "down"}[c.Up]
		}
		st, err := s.db.StatsSince(ctx, m.ID, time.Now().Add(-24*time.Hour))
		if err != nil {
			return nil, err
		}
		if st.Total > 0 {
			v.Uptime24h = float64(st.Successful) / float64(st.Total) * 100
		}
		v.AvgLatency = st.AvgLatency
		views = append(views, v)
	}
	return views, nil
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	views, err := s.views(ctx)
	if err != nil {
		s.logger.Error("dashboard query", "error", err)
		http.Error(w, "status temporarily unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := map[string]any{"Version": s.version, "Monitors": views, "Updated": time.Now().UTC().Format("15:04:05 UTC")}
	if err := s.tmpl.Execute(w, data); err != nil {
		s.logger.Error("render dashboard", "error", err)
	}
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	views, err := s.views(ctx)
	if err != nil {
		s.logger.Error("status query", "error", err)
		http.Error(w, "status temporarily unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(views)
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	_, _ = w.Write([]byte("ready\n"))
}
