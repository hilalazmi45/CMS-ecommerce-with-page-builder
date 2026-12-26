package http

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/support"
)

// Server replaces the framework's runner, which sets no timeouts and trusts
// X-Forwarded-For from every client.
type Server struct{ server *http.Server }

func (s *Server) Signature() string { return "http" }
func (s *Server) ShouldRun() bool   { return true }

func (s *Server) Run() error {
	config := facades.Config()
	handler, err := Handler()
	if err != nil {
		return err
	}

	s.server = &http.Server{
		Addr:              net.JoinHostPort(config.GetString("http.listen_host"), config.GetString("http.listen_port")),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	if err := s.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (s *Server) Shutdown() error {
	if s.server == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	return s.server.Shutdown(ctx)
}

// Handler is the complete application, as every request reaches it.
func Handler() (http.Handler, error) {
	proxies, err := parseProxies(facades.Config().GetString("http.trusted_proxies"))
	if err != nil {
		return nil, err
	}

	return secure(headAsGet(trustProxies(proxies, facades.Route()))), nil
}

// secure adds the security headers to every response, static files and errors included.
func secure(next http.Handler) http.Handler {
	onlyHTTPS := facades.Config().GetString("app.env") == "production" && strings.HasPrefix(support.AppURL(), "https://")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "SAMEORIGIN")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Content-Security-Policy", "base-uri 'self'; frame-ancestors 'self'; object-src 'none'")
		if onlyHTTPS {
			header.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// headAsGet answers HEAD on every page, as Laravel does. The server drops the body.
func headAsGet(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			r = r.Clone(r.Context())
			r.Method = http.MethodGet
		}
		next.ServeHTTP(w, r)
	})
}

func trustProxies(proxies []netip.Prefix, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client := ""
		if peer, err := netip.ParseAddrPort(r.RemoteAddr); err == nil && isProxy(proxies, peer.Addr()) {
			client = clientAddress(proxies, r.Header.Values("X-Forwarded-For"))
		}

		r.Header.Del("X-Real-Ip")
		if client == "" {
			r.Header.Del("X-Forwarded-For")
		} else {
			r.Header.Set("X-Forwarded-For", client)
		}
		next.ServeHTTP(w, r)
	})
}
