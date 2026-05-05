package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/millenxs/rinha-de-backend-2026-go/internal/app"
	"github.com/millenxs/rinha-de-backend-2026-go/internal/domain"
)

type Server struct {
	app *app.App
	mux *http.ServeMux
}

func New(app *app.App) *Server {
	s := &Server{app: app, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /ready", s.ready)
	s.mux.HandleFunc("POST /fraud-score", s.fraudScore)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) fraudScore(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req domain.FraudRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	vec, err := s.app.Vectorizer.Vectorize(req)
	if err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	score, ok := s.app.Index.FraudScore(r.Context(), vec)
	if !ok {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(domain.FraudResponse{
		Approved:   score < 0.6,
		FraudScore: score,
	})
}
