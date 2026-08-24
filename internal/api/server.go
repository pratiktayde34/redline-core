package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/pratiktayde34/redline-core/internal/db"
)

type Server struct {
	db  *db.DAO
	mux *http.ServeMux
}

func NewServer(database *db.DAO) *Server {
	s := &Server{
		db:  database,
		mux: http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Simple request logging
	log.Printf("%s %s", r.Method, r.URL.Path)
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	// Public routes
	s.mux.HandleFunc("GET /api/v1/system/status", s.handleSystemStatus)
	s.mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	
	// Protected API routes
	// Note: In Go 1.22 we can wrap handlers securely
	s.mux.Handle("GET /api/v1/projects", s.authMiddleware(http.HandlerFunc(s.handleGetProjects)))
	s.mux.Handle("POST /api/v1/projects", s.authMiddleware(http.HandlerFunc(s.handleCreateProject)))
	s.mux.Handle("GET /api/v1/projects/{id}", s.authMiddleware(http.HandlerFunc(s.handleGetProject)))
}

func (s *Server) handleSystemStatus(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{"status": "ok", "version": "3.1.1"}
	WriteJSON(w, http.StatusOK, response)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	// Placeholder for Login
	WriteJSON(w, http.StatusOK, map[string]string{"token": "dev-token"})
}

func (s *Server) handleGetProjects(w http.ResponseWriter, r *http.Request) {
	// Placeholder for Projects
	WriteJSON(w, http.StatusOK, []string{})
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	WriteJSON(w, http.StatusOK, map[string]string{"id": id, "name": "example-project"})
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

// WriteJSON is a helper for sending JSON responses
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
