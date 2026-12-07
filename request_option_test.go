package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"go.clever-cloud.dev/client"
)

// A header given to one call is sent on that call only, by every method, and
// again on each retry.
func TestWithRequestHeader(t *testing.T) {
	t.Parallel()

	var (
		mu   sync.Mutex
		seen []string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("X-Test"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	c := client.New(client.WithEndpoint(server.URL))
	header := client.WithRequestHeader("X-Test", "on")

	calls := map[string]func() error{
		"get":    func() error { return client.Get[map[string]any](t.Context(), c, "/", header).Error() },
		"post":   func() error { return client.Post[map[string]any](t.Context(), c, "/", nil, header).Error() },
		"put":    func() error { return client.Put[map[string]any](t.Context(), c, "/", nil, header).Error() },
		"patch":  func() error { return client.Patch[map[string]any](t.Context(), c, "/", nil, header).Error() },
		"delete": func() error { return client.Delete[map[string]any](t.Context(), c, "/", header).Error() },
		"none":   func() error { return client.Get[map[string]any](t.Context(), c, "/").Error() },
		"nil":    func() error { return client.Get[map[string]any](t.Context(), c, "/", nil).Error() },
	}
	for name, call := range calls {
		mu.Lock()
		seen = nil
		mu.Unlock()

		if err := call(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		want := "on"
		if name == "none" || name == "nil" {
			want = ""
		}
		if len(seen) != 1 || seen[0] != want {
			t.Errorf("%s: X-Test = %q, want %q", name, seen, want)
		}
	}
}

func TestWithRequestHeader_retried(t *testing.T) {
	t.Parallel()

	var seen []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("X-Test"))
		w.Header().Set("Content-Type", "application/json")
		if len(seen) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"message":"busy"}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	c := client.New(
		client.WithEndpoint(server.URL),
		client.WithRetryPolicy(func(_ context.Context, _ *http.Request, _ *client.APIError, retries int) bool { return retries == 0 }),
	)

	if err := client.Get[map[string]any](t.Context(), c, "/", client.WithRequestHeader("X-Test", "on")).Error(); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0] != "on" || seen[1] != "on" {
		t.Errorf("X-Test on each attempt = %q, want [on on]", seen)
	}
}
