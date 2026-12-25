package http

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/goravel/framework/facades"
)

// Server replaces the framework's runner, which sets no timeouts and trusts
// X-Forwarded-For from every client.
type Server struct{ server *http.Server }

func (s *Server) Signature() string { return "http" }
func (s *Server) ShouldRun() bool   { return true }

func (s *Server) Run() error {
	config := facades.Config()
	proxies, err := parseProxies(config.GetString("http.trusted_proxies"))
	if err != nil {
		return err
	}

	s.server = &http.Server{
		Addr:              net.JoinHostPort(config.GetString("http.listen_host"), config.GetString("http.listen_port")),
		Handler:           trustProxies(proxies, facades.Route()),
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

func trustProxies(proxies []netip.Prefix, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !fromProxy(proxies, r.RemoteAddr) {
			r.Header.Del("X-Forwarded-For")
			r.Header.Del("X-Real-Ip")
		}
		next.ServeHTTP(w, r)
	})
}

func fromProxy(proxies []netip.Prefix, remote string) bool {
	address, err := netip.ParseAddrPort(remote)
	if err != nil {
		return false
	}
	for _, proxy := range proxies {
		if proxy.Contains(address.Addr().Unmap()) {
			return true
		}
	}

	return false
}
