package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/goravel/framework/facades"
)

var visitors atomic.Uint32

// client is one browser with its own cookies and address.
type client struct {
	t       *testing.T
	http    http.Client
	address string
	headers map[string]string
	// home is a page this visitor may open.
	home string
}

type response struct {
	*http.Response
	body string
}

type page struct {
	Component string                     `json:"component"`
	Props     map[string]json.RawMessage `json:"props"`
}

func newClient(t *testing.T) *client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	check(t, err)

	number := visitors.Add(1)
	c := &client{t: t, address: fmt.Sprintf("10.0.%d.%d", number/250, number%250+1), headers: map[string]string{}, home: "/login"}
	c.http = http.Client{Jar: jar, Transport: c, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	return c
}

// RoundTrip hands the request to the application without a network.
func (c *client) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.RemoteAddr, r.RequestURI = c.address+":40000", r.URL.RequestURI()
	if r.Body == nil {
		r.Body = http.NoBody
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, r)

	return recorder.Result(), nil
}

func (c *client) do(method, path string, body io.Reader, headers map[string]string) *response {
	c.t.Helper()
	request, err := http.NewRequest(method, appURL+path, body)
	check(c.t, err)
	for _, set := range []map[string]string{c.headers, headers} {
		for name, value := range set {
			request.Header.Set(name, value)
		}
	}
	result, err := c.http.Do(request)
	check(c.t, err)
	defer func() { _ = result.Body.Close() }()
	content, err := io.ReadAll(result.Body)
	check(c.t, err)

	return &response{result, string(content)}
}

// get visits a page as the Inertia client does and returns its JSON.
func (c *client) get(path string) *response {
	c.t.Helper()
	return c.do(http.MethodGet, path, nil, map[string]string{
		"X-Inertia": "true", "X-Inertia-Version": facades.Vite().ManifestHash(), "Accept": "text/html, application/xhtml+xml",
		"X-Requested-With": "XMLHttpRequest",
	})
}

// send submits a form from a page of the shop, with the CSRF token.
func (c *client) send(method, path string, form any) *response {
	c.t.Helper()
	if c.cookie("XSRF-TOKEN") == "" {
		c.get("/login")
	}
	body, err := json.Marshal(form)
	check(c.t, err)

	return c.do(method, path, bytes.NewReader(body), map[string]string{
		"X-Inertia": "true", "Content-Type": "application/json", "Accept": "text/html, application/xhtml+xml",
		"X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": c.cookie("XSRF-TOKEN"), "Referer": appURL + "/previous",
	})
}

func (c *client) post(path string, form any) *response {
	c.t.Helper()
	return c.send(http.MethodPost, path, form)
}

// fetch calls an address as the page builder does, which reads the JSON itself.
func (c *client) fetch(method, path string, body any) *response {
	c.t.Helper()
	if c.cookie("XSRF-TOKEN") == "" {
		c.get("/login")
	}
	encoded, err := json.Marshal(body)
	check(c.t, err)

	return c.do(method, path, bytes.NewReader(encoded), map[string]string{
		"Content-Type": "application/json", "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": c.cookie("XSRF-TOKEN"),
	})
}

func (c *client) cookie(name string) string {
	site, _ := url.Parse(appURL)
	for _, cookie := range c.http.Jar.Cookies(site) {
		if cookie.Name == name {
			return cookie.Value
		}
	}

	return ""
}

func (c *client) setCookie(name, value string) {
	site, _ := url.Parse(appURL)
	c.http.Jar.SetCookies(site, []*http.Cookie{{Name: name, Value: value, Path: "/"}})
}

func (c *client) signIn(email, password string) *response {
	c.t.Helper()
	return c.post("/login", map[string]any{"email": email, "password": password})
}

// errors reads the messages the next page shows after a refused form.
func (c *client) errors() map[string]string {
	c.t.Helper()
	messages := map[string]string{}
	c.get(c.home).prop(c.t, "errors", &messages)

	return messages
}

func (c *client) flash() (messages struct{ Success, Error string }) {
	c.t.Helper()
	c.get(c.home).prop(c.t, "flash", &messages)

	return messages
}

// user is the email of whoever the pages say is signed in, or empty.
func (c *client) user() string {
	c.t.Helper()
	result := c.get("/login")
	if result.StatusCode != http.StatusOK {
		result.redirectsTo(c.t, "/dashboard")
		result = c.get("/dashboard")
	}
	var auth struct{ User *struct{ Email string } }
	result.prop(c.t, "auth", &auth)
	if auth.User == nil {
		return ""
	}

	return auth.User.Email
}

func (r *response) page(t *testing.T) page {
	t.Helper()
	if r.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; want a page. Body: %.300s", r.StatusCode, r.body)
	}
	var p page
	check(t, json.Unmarshal([]byte(r.body), &p))

	return p
}

func (r *response) prop(t *testing.T, name string, target any) {
	t.Helper()
	value, ok := r.page(t).Props[name]
	if !ok {
		t.Fatalf("the page has no prop %q", name)
	}
	check(t, json.Unmarshal(value, target))
}

// json reads an answer that is not a page.
func (r *response) json(t *testing.T, status int, target any) {
	t.Helper()
	r.hasStatus(t, status)
	check(t, json.Unmarshal([]byte(r.body), target))
}

func (r *response) redirectsTo(t *testing.T, path string) {
	t.Helper()
	if location := r.Header.Get("Location"); (r.StatusCode != 302 && r.StatusCode != 303) || location != appURL+path {
		t.Fatalf("got %d %q; want a redirect to %q. Body: %.300s", r.StatusCode, location, path, r.body)
	}
}

func (r *response) hasStatus(t *testing.T, status int) {
	t.Helper()
	if r.StatusCode != status {
		t.Fatalf("status = %d (%q); want %d. Body: %.300s", r.StatusCode, r.Header.Get("Location"), status, r.body)
	}
}
