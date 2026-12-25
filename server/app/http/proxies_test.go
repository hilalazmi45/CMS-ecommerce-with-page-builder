package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestForwardedForIsOnlyTrustedFromProxies(t *testing.T) {
	proxies, err := parseProxies("10.0.0.0/8, 192.0.2.7")
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]string{
		"10.1.2.3:1234":          "203.0.113.9",
		"192.0.2.7:1234":         "203.0.113.9",
		"[::ffff:10.1.2.3]:1234": "203.0.113.9",
		"198.51.100.4:1234":      "",
		"not an address":         "",
	}

	for remote, want := range tests {
		t.Run(remote, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.RemoteAddr = remote
			request.Header.Set("X-Forwarded-For", "203.0.113.9")

			var got string
			trustProxies(proxies, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("X-Forwarded-For")
			})).ServeHTTP(httptest.NewRecorder(), request)

			if got != want {
				t.Fatalf("X-Forwarded-For = %q; want %q", got, want)
			}
		})
	}
}

func TestParseProxiesRejectsTypos(t *testing.T) {
	for _, list := range []string{"10.0.0.0/99", "localhost"} {
		if _, err := parseProxies(list); err == nil {
			t.Errorf("parseProxies(%q) accepted a bad value", list)
		}
	}
}
