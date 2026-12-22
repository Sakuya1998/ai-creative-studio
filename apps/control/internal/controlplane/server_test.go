package controlplane

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHealthAndReadiness(t *testing.T) {
	depErr := errors.New("dependency connection details")
	s := New(func(context.Context) error { return depErr })

	probe(t, s, "/healthz", http.StatusOK, `{"status":"ok"}`)
	probe(t, s, "/readyz", http.StatusServiceUnavailable, `{"status":"not_ready"}`)
	s.ready.Store(true)
	probe(t, s, "/readyz", http.StatusServiceUnavailable, `{"status":"not_ready"}`)
	probe(t, s, "/healthz", http.StatusOK, `{"status":"ok"}`)
	depErr = nil
	probe(t, s, "/readyz", http.StatusOK, `{"status":"ready"}`)
}

func TestReadinessRejectsMissingProbe(t *testing.T) {
	s := New(nil)
	s.ready.Store(true)
	probe(t, s, "/readyz", http.StatusServiceUnavailable, `{"status":"not_ready"}`)
}

func TestReadinessTimesOut(t *testing.T) {
	s := New(func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("dependency probe has no deadline")
		}
		<-ctx.Done()
		return ctx.Err()
	})
	s.ready.Store(true)
	s.probeTimeout = 20 * time.Millisecond
	probe(t, s, "/readyz", http.StatusServiceUnavailable, `{"status":"not_ready"}`)
}

func probe(t *testing.T, s *Server, path string, code int, body string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	if recorder.Code != code || strings.TrimSpace(recorder.Body.String()) != body {
		t.Fatalf("%s = %d %s; want %d %s", path, recorder.Code, recorder.Body.String(), code, body)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("%s content type = %q", path, got)
	}
}

func TestShutdownDrainsInFlightRequest(t *testing.T) {
	s := New()
	started := make(chan struct{})
	release := make(chan struct{})
	mux := s.http.Handler.(*http.ServeMux)
	mux.HandleFunc("GET /work", func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = io.WriteString(w, "finished")
	})
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
		_ = s.http.Close()
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- s.Run(ctx, listener) }()

	client := &http.Client{Timeout: 3 * time.Second}
	result := make(chan error, 1)
	go func() {
		response, err := client.Get("http://" + listener.Addr().String() + "/work")
		if err == nil {
			defer response.Body.Close()
			var body []byte
			body, err = io.ReadAll(response.Body)
			if err == nil && (response.StatusCode != http.StatusOK || string(body) != "finished") {
				err = errors.New("the in-flight request did not finish successfully")
			}
		}
		result <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not enter the handler")
	}
	probe(t, s, "/readyz", http.StatusOK, `{"status":"ready"}`)
	cancel()
	deadline := time.After(3 * time.Second)
	for s.ready.Load() {
		select {
		case <-deadline:
			t.Fatal("server stayed ready after shutdown began")
		case <-time.After(time.Millisecond):
		}
	}
	probe(t, s, "/readyz", http.StatusServiceUnavailable, `{"status":"not_ready"}`)
	select {
	case err := <-stopped:
		t.Fatalf("server returned before draining: %v", err)
	default:
	}
	close(release)
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("request did not finish")
	}
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not stop after draining")
	}
}
