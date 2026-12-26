package inertia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goravel/framework/facades"
)

const (
	maxSSRResponse = 16 << 20
	// maxQueue is how long a visitor waits for a free slot when Node is busy.
	maxQueue = 250 * time.Millisecond
)

var errBusy = errors.New("all SSR slots are busy")

type rendered struct {
	Head []string `json:"head"`
	Body string   `json:"body"`
}

type gateway struct {
	client  *http.Client
	target  func() string
	timeout time.Duration
	slots   chan struct{}
	lastLog atomic.Int64
}

var ssr = sync.OnceValue(func() *gateway {
	config := facades.Config()
	concurrency := max(1, config.GetInt("inertia.ssr_concurrency"))

	return &gateway{
		client: &http.Client{Transport: &http.Transport{
			MaxIdleConnsPerHost: concurrency,
			IdleConnTimeout:     30 * time.Second,
		}},
		target:  func() string { return ssrTarget(config.GetString("inertia.ssr_url")) },
		timeout: time.Duration(config.GetInt("inertia.ssr_timeout_ms")) * time.Millisecond,
		slots:   make(chan struct{}, concurrency),
	}
})

// render returns nil when Node is down, slow or full; the browser then renders
// the page itself.
func (g *gateway) render(ctx context.Context, page []byte) *rendered {
	queue := time.NewTimer(maxQueue)
	defer queue.Stop()

	select {
	case g.slots <- struct{}{}:
		defer func() { <-g.slots }()
	case <-queue.C:
		g.warn(errBusy)
		return nil
	case <-ctx.Done():
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	result, err := g.post(ctx, page)
	if err != nil {
		g.warn(err)
		return nil
	}

	return result
}

func (g *gateway) post(ctx context.Context, page []byte) (*rendered, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, g.target(), bytes.NewReader(page))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := g.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SSR server answered %d", response.StatusCode)
	}

	var result rendered
	if err := json.NewDecoder(io.LimitReader(response.Body, maxSSRResponse)).Decode(&result); err != nil {
		return nil, err
	}
	if result.Body == "" {
		return nil, errors.New("SSR server returned an empty body")
	}

	return &result, nil
}

// ssrTarget is Vite's own SSR endpoint while the dev server runs.
func ssrTarget(production string) string {
	if vite := facades.Vite(); vite.IsRunningHot() {
		if asset, err := vite.Asset(entry); err == nil {
			return strings.TrimSuffix(asset, "/"+entry) + "/__inertia_ssr"
		}
	}

	return production
}

func (g *gateway) warn(err error) {
	now := time.Now().Unix()
	if last := g.lastLog.Load(); now-last >= 10 && g.lastLog.CompareAndSwap(last, now) {
		facades.Log().Warningf("SSR unavailable, falling back to client rendering: %v", err)
	}
}
