package support

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/goravel/framework/facades"
)

// AppURL is APP_URL without a trailing slash. Links never use the Host header.
func AppURL() string { return strings.TrimRight(facades.Config().GetString("app.url"), "/") }

// Port is nil when the URL uses its scheme's default port.
func Port(u *url.URL) *int {
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		return nil
	}

	return &port
}
