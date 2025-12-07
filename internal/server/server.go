package server

import (
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"nano/internal/storage"
)

type Server struct {
	Store storage.Storage
}

func New(store storage.Storage) *Server {
	return &Server{Store: store}
}

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Maneja PUT/GET a /v1/{owner}/{path...}
	mux.HandleFunc("/v1/", s.handleFiles)

	return mux
}

func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	// /v1/{owner}/{path...}
	trimmed := strings.TrimPrefix(r.URL.Path, "/v1/")
	if trimmed == "" || trimmed == "/" {
		http.Error(w, "missing owner or path", http.StatusBadRequest)
		return
	}

	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "missing owner or path", http.StatusBadRequest)
		return
	}

	owner := parts[0]
	path := parts[1]

	switch r.Method {
	case http.MethodPut:
		defer r.Body.Close()

		if err := s.Store.Put(owner, path, r.Body); err != nil {
			log.Printf("PUT error owner=%s path=%s: %v", owner, path, err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)

	case http.MethodGet:
		rc, err := s.Store.Get(owner, path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			log.Printf("GET error owner=%s path=%s: %v", owner, path, err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		defer rc.Close()

		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.Copy(w, rc)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
