package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// CheckFunc reports nil when a dependency is reachable.
type CheckFunc = func(ctx context.Context) error

type Checker struct {
	timeout time.Duration
	checks  map[string]CheckFunc
}

func New(timeout time.Duration, checks map[string]CheckFunc) *Checker {
	return &Checker{timeout: timeout, checks: checks}
}

type result struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

type response struct {
	Status string            `json:"status"`
	Checks map[string]result `json:"checks"`
}

func (c *Checker) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", c.readyz)
	return mux
}

func (c *Checker) readyz(w http.ResponseWriter, r *http.Request) {
	results := make(map[string]result, len(c.checks))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for name, fn := range c.checks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(r.Context(), c.timeout)
			defer cancel()

			res := result{OK: true}
			if err := fn(ctx); err != nil {
				res = result{Error: err.Error()}
			}
			mu.Lock()
			results[name] = res
			mu.Unlock()
		}()
	}
	wg.Wait()

	status, code := "ok", http.StatusOK
	for _, res := range results {
		if !res.OK {
			status, code = "unavailable", http.StatusServiceUnavailable
			break
		}
	}
	writeJSON(w, code, response{Status: status, Checks: results})
}

// Serve runs the admin server until ctx is cancelled, then shuts it down.
func (c *Checker) Serve(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           c.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.InfoContext(ctx, "admin server listening", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
