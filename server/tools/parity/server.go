package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	inertiaVersion = regexp.MustCompile(`"version":"([^"]*)"`)
	// Laravel adds a hash of the guard's class name.
	rememberCookie = regexp.MustCompile(`^remember_web_[0-9a-f]{40}$`)
)

type server struct {
	address  string
	visitors map[string]*visitor
	saved    map[string]string
}

type visitor struct {
	client  http.Client
	version string
	page    string
}

type answer struct {
	status  int
	headers map[string]string
	cookies []string
	body    any
}

func newServer(address string) *server {
	return &server{address: strings.TrimRight(address, "/"), visitors: map[string]*visitor{}, saved: map[string]string{}}
}

// visit sends one step and, like the browser, follows a redirect once.
func (s *server) visit(step step) ([]answer, error) {
	who, err := s.visitor(step.As)
	if err != nil {
		return nil, err
	}

	path := s.fill(step.Path)
	first, err := s.send(who, step, path)
	if err != nil {
		return nil, err
	}
	for name, where := range step.Save {
		value, ok := find(first.body, strings.Split(where, "/"))
		if !ok {
			return nil, fmt.Errorf("%s has no %s to save", s.address, where)
		}
		s.saved[name] = fmt.Sprint(value)
	}

	target, redirected := strings.CutPrefix(first.headers["Location"], "{origin}")
	if !redirected {
		if step.Method == "" || step.Method == http.MethodGet {
			who.page = path
		}
		return []answer{first}, nil
	}
	who.page = target
	next, err := s.send(who, step.asPage(), target)

	return []answer{first, next}, err
}

func (s step) asPage() step { return step{As: s.As, JSON: s.JSON} }

func (s *server) visitor(name string) (*visitor, error) {
	if who, ok := s.visitors[name]; ok {
		return who, nil
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	who := &visitor{page: "/login", client: http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}}

	// The first full page gives the cookies and the version of the React build.
	response, err := who.client.Get(s.address + "/login")
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	html, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if match := inertiaVersion.FindSubmatch(html); match != nil {
		who.version = string(match[1])
	}
	s.visitors[name] = who

	return who, nil
}

func (s *server) send(who *visitor, step step, path string) (answer, error) {
	method := step.Method
	if method == "" {
		method = http.MethodGet
	}
	body, contentType, err := s.body(step)
	if err != nil {
		return answer{}, err
	}
	request, err := http.NewRequest(method, s.address+path, body)
	if err != nil {
		return answer{}, err
	}

	request.Header.Set("X-Requested-With", "XMLHttpRequest")
	request.Header.Set("Referer", s.address+who.page)
	if method != http.MethodGet {
		request.Header.Set("Content-Type", contentType)
		request.Header.Set("X-XSRF-TOKEN", who.cookie(s.address, "XSRF-TOKEN"))
	}
	if step.JSON {
		request.Header.Set("Accept", "application/json")
	} else {
		request.Header.Set("Accept", "text/html, application/xhtml+xml")
		request.Header.Set("X-Inertia", "true")
		request.Header.Set("X-Inertia-Version", who.version)
	}

	response, err := who.client.Do(request)
	if err != nil {
		return answer{}, err
	}
	defer func() { _ = response.Body.Close() }()

	return s.read(response)
}

func (s *server) body(step step) (body *bytes.Buffer, contentType string, err error) {
	if step.File == nil {
		form, err := json.Marshal(step.Form)
		return bytes.NewBufferString(s.fill(string(form))), "application/json", err
	}

	body = &bytes.Buffer{}
	form := multipart.NewWriter(body)
	for name, value := range step.Form {
		if err := form.WriteField(name, fmt.Sprint(value)); err != nil {
			return nil, "", err
		}
	}
	part, err := form.CreateFormFile("file", step.File.Name)
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(append(step.File.Base64, step.File.Text...)); err != nil {
		return nil, "", err
	}

	return body, form.FormDataContentType(), form.Close()
}

func (s *server) read(response *http.Response) (answer, error) {
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return answer{}, err
	}

	result := answer{status: response.StatusCode, headers: map[string]string{}}
	for _, name := range []string{"Location", "Cache-Control", "Vary", "X-Inertia", "X-RateLimit-Limit"} {
		result.headers[name] = strings.ReplaceAll(response.Header.Get(name), s.address, "{origin}")
	}
	for _, cookie := range response.Cookies() {
		result.cookies = append(result.cookies, rememberCookie.ReplaceAllString(cookie.Name, "remember_web"))
	}
	slices.Sort(result.cookies)

	// Error pages are not compared word by word: Laravel's are HTML.
	if strings.Contains(response.Header.Get("Content-Type"), "json") {
		result.headers["Content-Type"] = "json"
		err = json.Unmarshal(content, &result.body)
	}

	return result, err
}

func (v *visitor) cookie(address, name string) string {
	site, err := url.Parse(address)
	if err != nil {
		return ""
	}
	for _, cookie := range v.client.Jar.Cookies(site) {
		if cookie.Name == name {
			value, _ := url.QueryUnescape(cookie.Value)
			return value
		}
	}

	return ""
}

func (s *server) fill(text string) string {
	for name, value := range s.saved {
		text = strings.ReplaceAll(text, `"{#`+name+`}"`, value)
		text = strings.ReplaceAll(text, "{"+name+"}", value)
	}

	return text
}
