package inertia

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newGateway(t *testing.T, slots int, handler http.HandlerFunc) *gateway {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	g := &gateway{
		client:  server.Client(),
		target:  func() string { return server.URL },
		timeout: 100 * time.Millisecond,
		slots:   make(chan struct{}, slots),
	}
	g.lastLog.Store(time.Now().Unix()) // no application, so no logger

	return g
}

func TestSSRReturnsTheRenderedPage(t *testing.T) {
	g := newGateway(t, 1, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"head":["<title>x</title>"],"body":"<div>ok</div>"}`))
	})

	got := g.render(t.Context(), []byte(`{}`))
	if got == nil || got.Body != "<div>ok</div>" || len(got.Head) != 1 {
		t.Fatalf("render() = %+v", got)
	}
}

func TestSSRFallsBackToTheBrowser(t *testing.T) {
	handlers := map[string]http.HandlerFunc{
		"slow":    func(http.ResponseWriter, *http.Request) { time.Sleep(200 * time.Millisecond) },
		"error":   func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
		"garbage": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) },
		"empty":   func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"head":[],"body":""}`)) },
	}

	for name, handler := range handlers {
		t.Run(name, func(t *testing.T) {
			if got := newGateway(t, 1, handler).render(t.Context(), []byte(`{}`)); got != nil {
				t.Fatalf("render() = %+v; want nil", got)
			}
		})
	}
}

func TestSSRDoesNotQueueForeverWhenBusy(t *testing.T) {
	g := newGateway(t, 1, func(http.ResponseWriter, *http.Request) { t.Error("request was sent without a free slot") })
	g.slots <- struct{}{}

	start := time.Now()
	if got := g.render(t.Context(), []byte(`{}`)); got != nil || time.Since(start) > 2*maxQueue {
		t.Fatalf("render() = %+v after %s", got, time.Since(start))
	}
}
