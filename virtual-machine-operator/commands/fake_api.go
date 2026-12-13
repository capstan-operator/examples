package commands

import (
	"cmp"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/capstan-operator/capstan/console"

	"virtual-machine-operator/provider"
)

type fakeAPI struct{}

func (fakeAPI) Name() string { return "fake-api" }

func (fakeAPI) Description() string {
	return "Run an in-memory provider API server for local cluster verification"
}

func (fakeAPI) Run(ctx context.Context, c *console.Console) error {
	addr := cmp.Or(strings.TrimSpace(os.Getenv("FAKE_API_ADDR")), ":8090")

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %q: %w", addr, err)
	}

	srv := &http.Server{
		Handler:           newFakeHandler(strings.TrimSpace(os.Getenv("FAKE_API_TOKEN"))),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	shutdown := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancelShutdown := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancelShutdown()
		shutdown <- srv.Shutdown(shutdownCtx)
	}()

	c.Infof("fake provider API listening on %s", listener.Addr())

	serveErr := srv.Serve(listener)
	cancel()
	shutdownErr := <-shutdown

	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return fmt.Errorf("serve fake API: %w", serveErr)
	}
	if shutdownErr != nil {
		return fmt.Errorf("shut down fake API: %w", shutdownErr)
	}

	return nil
}

type fakeServer struct {
	token string
	mu    sync.Mutex
	byKey map[string]*provider.Machine
	next  int
}

func newFakeHandler(token string) http.Handler {
	s := &fakeServer{token: token, byKey: map[string]*provider.Machine{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("GET /vms", s.auth(s.list))
	mux.HandleFunc("POST /vms", s.auth(s.create))
	mux.HandleFunc("DELETE /vms/{id}", s.auth(s.remove))

	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	if _, err := w.Write([]byte("ok")); err != nil {
		slog.ErrorContext(r.Context(), "write health response", "error", err)
	}
}

func (s *fakeServer) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		want := []byte("Bearer " + s.token)
		if s.token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (s *fakeServer) create(w http.ResponseWriter, r *http.Request) {
	var req provider.Machine
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, "missing Idempotency-Key", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	m, found := s.byKey[key]
	if !found {
		s.next++
		req.ID = fmt.Sprintf("vm-%04d", s.next)
		req.Phase = "Provisioning"
		s.byKey[key] = &req
		writeJSON(w, http.StatusCreated, req)
		return
	}
	m.Phase = "Running"
	writeJSON(w, http.StatusOK, m)
}

func (s *fakeServer) list(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]provider.Machine, 0, len(s.byKey))
	for _, m := range s.byKey {
		out = append(out, *m)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *fakeServer) remove(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, m := range s.byKey {
		if m.ID == id {
			delete(s.byKey, key)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "encode response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.Error("write fake API response", "error", err)
	}
}
