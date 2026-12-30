package sanitize

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func TestHTMLKeepsFormatting(t *testing.T) {
	for _, text := range []string{
		"Plain text & an ampersand",
		`<p>Hello <strong>world</strong><br>next</p>`,
		`<a href="https://example.test/a?b=1&amp;c=2" rel="noopener" target="_blank">link</a>`,
		`<a href="/product/{product.title}">{product.title}</a> <a href="#sizes">sizes</a> <a href="mailto:a@example.test">mail</a>`,
		`<img src="/storage/a.webp" srcset="/a.webp 1x, /b.webp 2x" alt="A &quot;big&quot; one" width="10">`,
		`<table><tbody><tr><td colspan="2" style="color: red; padding: 1px">x</td></tr></tbody></table>`,
		`<h2 id="sizes" class="a b" aria-label="Sizes">Sizes</h2><ul><li>One</li></ul>`,
		`<span style="background: url('https://example.test/a.png')">x</span>`,
	} {
		if got := HTML(text); got != text {
			t.Errorf("HTML(%q) = %q", text, got)
		}
	}
}

func TestHTMLRemovesWhatCanRun(t *testing.T) {
	tests := map[string]string{
		`<script>alert(1)</script>ok`:                                        `ok`,
		`<img src=x onerror=alert(1)>`:                                       `<img src="x">`,
		`<img/src=x/onerror=alert(1)>`:                                       `<img src="x/onerror=alert(1)">`,
		`<IMG SRC="jav&#x09;ascript:alert(1)">`:                              `<img>`,
		`<a href="javascript:alert(1)">x</a>`:                                `<a>x</a>`,
		`<a href=" JaVaScRiPt:alert(1)">x</a>`:                               `<a>x</a>`,
		"<a href=\"java\nscript:alert(1)\">x</a>":                            `<a>x</a>`,
		"<a href=\"\x01javascript:alert(1)\">x</a>":                          `<a>x</a>`,
		`<a href="&#106;avascript:alert(1)">x</a>`:                           `<a>x</a>`,
		`<a href="data:text/html,<script>alert(1)</script>">x</a>`:           `<a>x</a>`,
		`<a href="vbscript:x">x</a>`:                                         `<a>x</a>`,
		`<a href="{page.title}">x</a>`:                                       `<a>x</a>`,
		`<a href="java{page.title}">x</a>`:                                   `<a>x</a>`,
		`<iframe src="https://evil.test"></iframe>ok`:                        `ok`,
		`<iframe srcdoc="<script>alert(1)</script>"></iframe>`:               ``,
		`<svg onload=alert(1)><script>alert(1)</script></svg>ok`:             `ok`,
		`<math><mi xlink:href="javascript:alert(1)">x</mi></math>`:           ``,
		`<style>body{display:none}</style>ok`:                                `ok`,
		`<object data="x"></object><embed src="x">ok`:                        `ok`,
		`<form action="https://evil.test"><input name=p><button>Go</button>`: `Go`,
		`<base href="https://evil.test/"><meta http-equiv=refresh>ok`:        `ok`,
		`<div style="width: expression(alert(1)); color: red">x</div>`:       `<div style="color: red">x</div>`,
		`<div style="background:url(javascript:alert(1))">x</div>`:           `<div>x</div>`,
		`<div title="{product.title}" onclick='x'>x</div>`:                   `<div title="{product.title}">x</div>`,
		`<div title={product.title}>x</div>`:                                 `<div title="{product.title}">x</div>`,
		`{product.title}<b>x`:                                                `{product.title}<b>x</b>`,
		`<b>1 < 2</b>`:                                                       `<b>1 &lt; 2</b>`,
		`<!--><script>alert(1)</script>-->`:                                  `--&gt;`,
		`<noscript><p title="</noscript><img src=x onerror=alert(1)>">`:      `<img src="x">"&gt;`,
	}
	for input, want := range tests {
		if got := HTML(input); got != want {
			t.Errorf("HTML(%q)\n got %q\nwant %q", input, got, want)
		}
	}
}

// Whatever a browser makes of the result, only allowed tags may appear in it.
func TestHTMLStaysCleanWhenABrowserReadsItAgain(t *testing.T) {
	for _, input := range []string{
		`<svg></p><style><a id="</style><img src=1 onerror=alert(1)>">`,
		`<math><mtext><table><mglyph><style><!--</style><img title="--&gt;&lt;img src=1 onerror=alert(1)&gt;">`,
		`<form><math><mtext></form><form><mglyph><style></math><img src onerror=alert(1)>`,
		`<select><style></select><img src=x onerror=alert(1)></style>`,
		`<title><a title="</title><img src=x onerror=alert(1)>">`,
		`<textarea><img title="</textarea><img src=x onerror=alert(1)>">`,
		`<xmp><p title="</xmp><img src=x onerror=alert(1)>">`,
		`<table><td><svg><desc><td></desc><script>alert(1)</script>`,
		"<a href=`javascript:alert(1)`>x</a>",
		`<p id="x" x="<" y=">"><!-- a --!><img src=x onerror=alert(1)>`,
		`<plaintext><img src=x onerror=alert(1)>`,
		strings.Repeat("<div>", 600) + `<img src=x onerror=alert(1)>`,
		strings.Repeat("<b>", 300) + `<img src=x onerror=alert(1)>`,
	} {
		once := HTML(input)
		if again := HTML(once); again != once {
			t.Errorf("HTML(%.80q) is not stable:\n%.300q\n%.300q", input, once, again)
		}
		nodes, err := html.ParseFragment(strings.NewReader(once), &html.Node{Type: html.ElementNode, Data: "p", DataAtom: atom.P})
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range nodes {
			for n := range node.Descendants() {
				_, allowed := allowedTags[n.Data]
				if n.Type == html.ElementNode && !allowed {
					t.Errorf("HTML(%.80q) leaves <%s>", input, n.Data)
				}
				for _, attribute := range n.Attr {
					if strings.HasPrefix(attribute.Key, "on") {
						t.Errorf("HTML(%.80q) leaves %s", input, attribute.Key)
					}
				}
			}
		}
	}
}

func TestCSSValue(t *testing.T) {
	for _, value := range []string{
		"red", "24px", "", "0 1px 2px rgba(0, 0, 0, 0.5)", "linear-gradient(90deg, #fff, #000)", "red !important",
		"url('https://example.test/a (1).png')", "url(/storage/a.png)", `url("data:image/png;base64,AAAA")`,
		`"Open Sans", 'Noto Sans', sans-serif`, "calc(100% - (2 * var(--gap)))", "repeat(2, minmax(0, 1fr))", `"\201C"`,
	} {
		if !CSSValue(value) {
			t.Errorf("CSSValue(%q) is refused", value)
		}
	}
	for _, value := range []string{
		"red; } body { display: none", "red}", "{", "red;", "</style><script>alert(1)</script>", `\7d`, "red /* x", "/* x */ red",
		"expression(alert(1))", "url(javascript:alert(1))", "url( 'java\tscript:alert(1)')", "url(data:text/html,x)",
		"url('a", "url(a", "calc((1px)", "1px)", `"unfinished`, "'a\nb'", `"\"; } body {"`, "@import 'x'", "url({page.title})", "red\x00",
	} {
		if CSSValue(value) {
			t.Errorf("CSSValue(%q) is accepted", value)
		}
	}
	for name, want := range map[string]bool{
		"color": true, "backgroundImage": true, "--brand": true, "-webkit-mask": true, "scrollBehavior": true,
		"behavior": false, "MozBinding": false, "-moz-binding": false, "color:red;x": false, "a b": false, "0": false, "": false,
	} {
		if got := CSSProperty(name); got != want {
			t.Errorf("CSSProperty(%q) = %v", name, got)
		}
	}
}

func TestStylesheet(t *testing.T) {
	const site = "https://shop.example.test"
	for _, css := range []string{
		"", "h2 { color: red }", "a, b > c { color: red; } /* note */ @media (max-width: 600px) { p { margin: 0 } }",
		`q::before { content: "\201C"; background: url(/storage/a.png) }`, "html { scroll-behavior: smooth }",
		"p { background: url('" + site + "/a.png') }",
	} {
		if got := Stylesheet(css, site); got != css {
			t.Errorf("Stylesheet(%q) = %q", css, got)
		}
	}
	for css, want := range map[string]string{
		"@import url(https://evil.test/a.css); h2 { color: red }":       "h2 { color: red }",
		"@IMPORT 'https://evil.test'; h2 { color: red }":                "h2 { color: red }",
		"a { background: url(https://evil.test/?a) } h2 { color: red }": "h2 { color: red }",
		"a { background: url('" + site + ".evil.test/a') }":             "",
		"a { background: url(//evil.test/a) }":                          "",
		"a { background: url(\"/\t/evil.test/a\") }":                    "",
		"a { background: image-set('https://evil.test/a' 1x) }":         "",
		`a { background: u\72l(https://evil.test) } h2 { color: red }`:  "h2 { color: red }",
		"h2 { color: red } } body { display: none }":                    "h2 { color: red } body { display: none }",
		"h2 { color: red": "",
		"h2 { color: red } </style><script>alert(1)</script> p { margin: 0 }": "h2 { color: red }",
		"/* { */ body { display: none }":                                      "",
		"a { width: expression(alert(1)) } h2 { color: red }":                 "h2 { color: red }",
		"a { behavior: url(/x.htc) }":                                         "",
		"a { -moz-binding: url(/x.xml#a) }":                                   "",
	} {
		if got := Stylesheet(css, site); got != want {
			t.Errorf("Stylesheet(%q)\n got %q\nwant %q", css, got, want)
		}
	}
}

func TestSVG(t *testing.T) {
	good := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 10 10">` +
		`<style>.a{fill:url(#g)}</style><defs><linearGradient id="g"><stop offset="0" stop-color="#fff"></stop></linearGradient></defs>` +
		`<path class="a" d="M0 0h10v10z" style="fill: url(#g)"></path><use xlink:href="#p"></use><text>1 &lt; 2</text></svg>`
	got, err := SVG([]byte(`<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "x"><!-- note -->` + good))
	if err != nil || string(got) != good {
		t.Fatalf("SVG() = %s, %v", got, err)
	}

	for _, attack := range []string{
		`<script>alert(1)</script>`,
		`<script xlink:href="https://evil.test/a.js"/>`,
		`<x:script xmlns:x="http://www.w3.org/2000/svg">alert(1)</x:script>`,
		`<foreignObject><body xmlns="http://www.w3.org/1999/xhtml"><img src="x" onerror="alert(1)"/></body></foreignObject>`,
		`<h:script xmlns:h="http://www.w3.org/1999/xhtml">alert(1)</h:script>`,
		`<a href="javascript:alert(1)"><text>alert</text></a>`,
		`<use href="https://evil.test/a.svg#x"/>`,
		`<use href="data:image/svg+xml;base64,AAAA#x"/>`,
		`<image href="https://evil.test/a.png"/>`,
		`<set attributeName="onmouseover" to="alert(1)"/>`,
		`<animate attributeName="href" values="javascript:alert(1)"/>`,
		`<rect onclick="alert(1)" ONLOAD="alert(1)"/>`,
		`<rect fill="url(https://evil.test/a)" style="fill:url(https://evil.test/a)"/>`,
		`<style>@import "https://evil.test/a.css";</style>`,
		`<style>rect{fill:url(<![CDATA[https://evil.test/a)}]]></style>`,
	} {
		got, err := SVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" onload="alert(1)">` + attack + `</svg>`))
		if err != nil {
			t.Errorf("SVG(%s): %v", attack, err)
		}
		for _, word := range []string{"script", "alert(1)", "evil", "onclick", "onload", "ONLOAD", "foreign", "data:", "import"} {
			if strings.Contains(string(got), word) {
				t.Errorf("SVG(%s) leaves %q: %s", attack, word, got)
			}
		}
	}

	for _, broken := range []string{
		"", "hello", "<html><svg></svg></html>", "<svg>", "<svg></svg><svg></svg>", `<svg a="1></svg>`, "<svg>&nbsp;</svg>",
		`<!DOCTYPE svg [<!ENTITY a "x">]><svg>&a;</svg>`, `<?xml version="1.0" encoding="utf-16"?><svg></svg>`,
	} {
		if got, err := SVG([]byte(broken)); err == nil {
			t.Errorf("SVG(%q) = %s", broken, got)
		}
	}
}
