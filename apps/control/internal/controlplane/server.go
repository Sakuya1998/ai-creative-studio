package controlplane

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
)

// Check probes a required dependency and must honor context cancellation.
type Check func(context.Context) error

type Server struct {
	http         *http.Server
	ready        atomic.Bool
	checks       []Check
	probeTimeout time.Duration
}

func New(checks ...Check) *Server {
	s := &Server{
		checks:       append([]Check(nil), checks...),
		probeTimeout: time.Second,
	}
	router := chi.NewRouter()
	router.Get("/healthz", liveness)
	router.Head("/healthz", liveness)
	router.Get("/readyz", s.readiness)
	router.Head("/readyz", s.readiness)
	s.http = &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return s
}

// Run owns listener and serves until ctx is canceled or serving fails.
func (s *Server) Run(ctx context.Context, listener net.Listener) error {
	if ctx.Err() != nil {
		return listener.Close()
	}
	serveErr := make(chan error, 1)
	s.ready.Store(true)
	defer s.ready.Store(false)
	go func() { serveErr <- s.http.Serve(listener) }()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve control plane HTTP: %w", err)
	case <-ctx.Done():
		s.ready.Store(false)
	}

	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := s.http.Shutdown(drain)
	if err != nil {
		err = errors.Join(fmt.Errorf("drain control plane HTTP: %w", err), s.http.Close())
	}
	if serve := <-serveErr; !errors.Is(serve, http.ErrServerClosed) {
		err = errors.Join(err, fmt.Errorf("serve control plane HTTP: %w", serve))
	}
	return err
}

func liveness(w http.ResponseWriter, _ *http.Request) {
	writeStatus(w, http.StatusOK, `{"status":"ok"}`)
}

func (s *Server) readiness(w http.ResponseWriter, r *http.Request) {
	if s.ready.Load() && s.dependenciesReady(r.Context()) && s.ready.Load() {
		writeStatus(w, http.StatusOK, `{"status":"ready"}`)
		return
	}
	writeStatus(w, http.StatusServiceUnavailable, `{"status":"not_ready"}`)
}

func (s *Server) dependenciesReady(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, s.probeTimeout)
	defer cancel()
	for _, check := range s.checks {
		if ctx.Err() != nil || check == nil || check(ctx) != nil {
			return false
		}
	}
	return ctx.Err() == nil
}

func writeStatus(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_, _ = io.WriteString(w, body+"\n")
}
