package server

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/traceid"

	"github.com/MarcieMarc425/go-server-template/internal/env"
	"github.com/MarcieMarc425/go-server-template/internal/logger"
)

const (
	NetworkTimeout = 60 * time.Second
)

type Server struct {
	HTTPHandler http.Handler
}

// NewServer initializes a new server with the provided configuration and sets up the HTTP handler.
func NewServer(cfg *env.Config) *Server {
	logger := logger.NewLogger(cfg)

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(traceid.Middleware)
	r.Use(logger.RequestLogger())
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(NetworkTimeout))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	})

	return &Server{
		HTTPHandler: r,
	}
}
