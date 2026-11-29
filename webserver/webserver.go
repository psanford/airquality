package webserver

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/psanford/airquality/history"
)

//go:embed index.html
var indexHTML []byte

type Server struct {
	hist *history.History
	mux  *http.ServeMux
}

func New(hist *history.History, gatherer prometheus.Gatherer) *Server {
	s := &Server{
		hist: hist,
		mux:  http.NewServeMux(),
	}

	s.mux.HandleFunc("GET /{$}", s.indexHandler)
	s.mux.HandleFunc("GET /api/current", s.currentHandler)
	s.mux.HandleFunc("GET /api/history", s.historyHandler)
	s.mux.Handle("GET /metrics", promhttp.HandlerFor(gatherer, promhttp.HandlerOpts{}))

	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

func (s *Server) currentHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.hist.Latest())
}

func (s *Server) historyHandler(w http.ResponseWriter, r *http.Request) {
	window := 24 * time.Hour
	if d := r.URL.Query().Get("window"); d != "" {
		var err error
		window, err = time.ParseDuration(d)
		if err != nil {
			http.Error(w, "bad window", http.StatusBadRequest)
			return
		}
	}

	writeJSON(w, s.hist.Points(time.Now().Add(-window)))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(v)
}
