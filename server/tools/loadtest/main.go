// Command loadtest keeps a fixed number of visitors busy on one URL and prints
// throughput and latency. Each visitor has its own connection and cookies.
//
//	go run ./tools/loadtest -url http://127.0.0.1:8127/product/x -c 50 -d 10s
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"slices"
	"sync"
	"time"
)

type sample struct {
	took time.Duration
	ok   bool
	ssr  bool
}

func main() {
	url := flag.String("url", "", "page to request")
	visitors := flag.Int("c", 50, "concurrent visitors")
	duration := flag.Duration("d", 10*time.Second, "measured time")
	warmup := flag.Duration("warmup", 3*time.Second, "time before measuring starts")
	version := flag.String("inertia", "", "asset version; sends an Inertia visit instead of a full page load")
	flag.Parse()

	start := time.Now().Add(*warmup)
	stop := start.Add(*duration)
	results := make([][]sample, *visitors)

	var wg sync.WaitGroup
	for i := range *visitors {
		wg.Go(func() { results[i] = visit(*url, *version, start, stop) })
	}
	wg.Wait()

	unserved := 0
	for _, samples := range results {
		if len(samples) == 0 {
			unserved++
		}
	}
	if unserved > 0 {
		fmt.Printf("WARNING: %d visitors were never answered, so the latency below is too good\n", unserved)
	}

	report(slices.Concat(results...), *duration)
}

func visit(url, version string, start, stop time.Time) []sample {
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 30 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 1}}
	var (
		samples []sample
		body    bytes.Buffer
	)

	for time.Now().Before(stop) {
		request, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			panic(err)
		}
		if version != "" {
			request.Header.Set("X-Inertia", "true")
			request.Header.Set("X-Inertia-Version", version)
		}

		began := time.Now()
		result := sample{}
		if response, err := client.Do(request); err == nil {
			body.Reset()
			_, err = io.Copy(&body, response.Body)
			_ = response.Body.Close()
			result.ok = err == nil && response.StatusCode == http.StatusOK
			result.ssr = bytes.Contains(body.Bytes(), []byte("data-server-rendered"))
		}
		result.took = time.Since(began)

		if began.After(start) {
			samples = append(samples, result)
		}
	}

	return samples
}

func report(samples []sample, duration time.Duration) {
	if len(samples) == 0 {
		fmt.Println("no samples")
		return
	}

	slices.SortFunc(samples, func(a, b sample) int { return int(a.took - b.took) })
	failed, ssr := 0, 0
	for _, s := range samples {
		if !s.ok {
			failed++
		}
		if s.ssr {
			ssr++
		}
	}
	at := func(p float64) int64 { return samples[int(p*float64(len(samples)-1))].took.Milliseconds() }

	fmt.Printf("%.0f req/s  p50 %d ms  p95 %d ms  p99 %d ms  failed %d/%d  server-rendered %d%%\n",
		float64(len(samples))/duration.Seconds(), at(0.5), at(0.95), at(0.99), failed, len(samples), 100*ssr/len(samples))
}
