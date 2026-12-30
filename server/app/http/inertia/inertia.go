// Package inertia builds Inertia v3 responses with the same props, headers and
// root document as the Laravel app.
package inertia

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"sync"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/support"
	resources "visual-commerce/resources/inertia"
)

const (
	headerInertia          = "X-Inertia"
	headerVersion          = "X-Inertia-Version"
	headerLocation         = "X-Inertia-Location"
	headerPartialComponent = "X-Inertia-Partial-Component"
	headerPartialData      = "X-Inertia-Partial-Data"
	headerPartialExcept    = "X-Inertia-Partial-Except"
)

type Props map[string]any

// Lazy is a prop that is only computed when the request asks for it.
type Lazy func() (any, error)

type page struct {
	Component   string         `json:"component"`
	Props       map[string]any `json:"props"`
	URL         string         `json:"url"`
	Version     string         `json:"version"`
	SharedProps []string       `json:"sharedProps"`
}

var root = template.Must(template.New("app").Parse(resources.AppTemplate))

// Render answers an Inertia visit with JSON and any other request with HTML.
func Render(ctx contractshttp.Context, component string, storefront pagebuilder.Context, props Props) contractshttp.Response {
	body, contentType, err := render(ctx, component, storefront, props)
	if err != nil {
		return Fail(ctx, err)
	}

	return ctx.Response().Data(http.StatusOK, contentType, body)
}

// Fail logs an unexpected error and shows the visitor nothing about it.
func Fail(ctx contractshttp.Context, err error) contractshttp.Response {
	facades.Log().WithContext(ctx).Error(err)
	return Refusal(ctx, http.StatusInternalServerError, "Server Error")
}

func Forbidden(ctx contractshttp.Context) contractshttp.AbortableResponse {
	return Refusal(ctx, http.StatusForbidden, "This action is unauthorized.")
}

func NotFound(ctx contractshttp.Context) contractshttp.AbortableResponse {
	return Refusal(ctx, http.StatusNotFound, "Not Found")
}

// Refusal answers with a short message, as JSON when the caller asked for JSON.
func Refusal(ctx contractshttp.Context, status int, message string) contractshttp.AbortableResponse {
	if ExpectsJSON(ctx.Request()) {
		return ctx.Response().Json(status, map[string]string{"message": message})
	}

	return ctx.Response().String(status, message)
}

func ExpectsJSON(request contractshttp.ContextRequest) bool {
	accept, _, _ := strings.Cut(request.Header("Accept"), ",")
	accept = strings.TrimSpace(accept)
	anyType := accept == "" || accept == "*/*" || accept == "*"

	return strings.Contains(accept, "/json") || strings.Contains(accept, "+json") ||
		(request.Header("X-Requested-With") == "XMLHttpRequest" && anyType)
}

func render(ctx contractshttp.Context, component string, storefront pagebuilder.Context, props Props) ([]byte, string, error) {
	request := ctx.Request()

	all := shared(ctx, storefront)
	names := sharedNames
	for name, value := range props {
		all[name] = value
	}

	resolved, err := resolve(all, selector(request, component))
	if err != nil {
		return nil, "", err
	}

	payload, err := json.Marshal(page{
		Component: component, Props: resolved, URL: request.Origin().URL.RequestURI(),
		Version: facades.Vite().ManifestHash(), SharedProps: names,
	})
	if err != nil {
		return nil, "", err
	}

	if request.Header(headerInertia) != "" {
		ctx.Response().Header(headerInertia, "true")
		return payload, "application/json", nil
	}

	html, err := document(ctx, payload)

	return html, "text/html; charset=utf-8", err
}

func document(ctx contractshttp.Context, payload []byte) ([]byte, error) {
	assets, err := assetTags()
	if err != nil {
		return nil, err
	}

	config := facades.Config()
	view := struct {
		Locale, Token, AppName     string
		Routes, Assets, Head, Body template.HTML
	}{
		Locale: strings.ReplaceAll(config.GetString("app.locale"), "_", "-"),
		Token:  ctx.Request().Session().Token(), AppName: config.GetString("app.name"),
		Routes: routesScript(), Assets: assets,
	}

	var result *rendered
	if config.GetBool("inertia.ssr") {
		result = ssr().render(ctx.Request().Origin().Context(), payload)
	}
	if result != nil {
		view.Head = template.HTML(strings.Join(result.Head, "\n"))
		view.Body = template.HTML(result.Body)
	} else {
		// json.Marshal escapes <, > and &, so the payload cannot close the tag.
		view.Body = template.HTML(`<script data-page="app" type="application/json">` + string(payload) + `</script><div id="app"></div>`)
	}

	var html bytes.Buffer
	html.Grow(len(payload) + len(view.Routes) + len(view.Assets) + len(view.Body))
	err = root.Execute(&html, view)

	return html.Bytes(), err
}

// selector decides which props a partial reload wants; errors are always sent.
func selector(request contractshttp.ContextRequest, component string) func(string) bool {
	if request.Header(headerInertia) == "" || request.Header(headerPartialComponent) != component {
		return func(string) bool { return true }
	}

	only, except := names(request.Header(headerPartialData)), names(request.Header(headerPartialExcept))

	return func(name string) bool {
		return name == "errors" || ((len(only) == 0 || only[name]) && !except[name])
	}
}

func names(header string) map[string]bool {
	set := map[string]bool{}
	for name := range strings.SplitSeq(header, ",") {
		if name = strings.TrimSpace(name); name != "" {
			name, _, _ = strings.Cut(name, ".")
			set[name] = true
		}
	}

	return set
}

func resolve(props Props, wanted func(string) bool) (map[string]any, error) {
	resolved := make(map[string]any, len(props))
	for name, value := range props {
		if !wanted(name) {
			continue
		}
		if lazy, ok := value.(Lazy); ok {
			var err error
			if value, err = lazy(); err != nil {
				return nil, err
			}
		}
		resolved[name] = value
	}

	return resolved, nil
}

type ziggyConfig struct {
	URL      string          `json:"url"`
	Port     *int            `json:"port"`
	Defaults any             `json:"defaults"`
	Routes   json.RawMessage `json:"routes"`
	Location string          `json:"location,omitempty"`
}

var compactRoutes = sync.OnceValue(func() json.RawMessage {
	var out bytes.Buffer
	if err := json.Compact(&out, resources.Routes); err != nil {
		panic(err)
	}

	return out.Bytes()
})

func ziggy() ziggyConfig {
	appURL := support.AppURL()
	config := ziggyConfig{URL: appURL, Defaults: []string{}, Routes: compactRoutes()}
	if parsed, err := url.Parse(appURL); err == nil {
		config.Port = support.Port(parsed)
	}

	return config
}

var routesScript = sync.OnceValue(func() template.HTML {
	config := ziggy()
	config.Defaults = struct{}{}
	encoded, err := json.Marshal(config)
	if err != nil {
		panic(err)
	}

	return template.HTML(`<script type="text/javascript">const Ziggy=` + string(encoded) + `;` + resources.ZiggyScript + `</script>`)
})
