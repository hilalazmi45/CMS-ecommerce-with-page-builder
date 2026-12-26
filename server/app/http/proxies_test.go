package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestForwardedForKeepsOnlyTheAddressOurProxySaw(t *testing.T) {
	proxies, err := parseProxies("10.0.0.0/8")
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		headers []string
		want    string
	}{
		"client adds its own":     {[]string{"1.1.1.1, 203.0.113.9"}, "203.0.113.9"},
		"client sends two values": {[]string{"1.1.1.1", "203.0.113.9"}, "203.0.113.9"},
		"two of our proxies":      {[]string{"1.1.1.1, 203.0.113.9, 10.9.9.9"}, "203.0.113.9"},
		"only our proxies":        {[]string{"10.8.8.8, 10.9.9.9"}, "10.8.8.8"},
		"IPv6":                    {[]string{"1.1.1.1, 2001:db8::7"}, "2001:db8::7"},
		"not an address":          {[]string{"203.0.113.9, unknown"}, ""},
		"no header":               {nil, ""},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.RemoteAddr = "10.1.2.3:1234"
			request.Header["X-Forwarded-For"] = test.headers
			request.Header.Set("X-Real-Ip", "1.1.1.1")

			trustProxies(proxies, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				if got := r.Header.Values("X-Forwarded-For"); strings.Join(got, "|") != test.want {
					t.Errorf("X-Forwarded-For = %q; want %q", got, test.want)
				}
				if got := r.Header.Get("X-Real-Ip"); got != "" {
					t.Errorf("X-Real-Ip = %q; want it removed", got)
				}
			})).ServeHTTP(httptest.NewRecorder(), request)
		})
	}
}
