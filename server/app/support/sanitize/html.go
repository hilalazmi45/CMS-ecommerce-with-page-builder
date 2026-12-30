package sanitize

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// allowedTags maps each tag to the attributes it may have besides globalAttributes.
var allowedTags = map[string][]string{
	"a":    {"href", "target", "rel", "name", "download", "hreflang"},
	"abbr": nil, "address": nil, "article": nil, "aside": nil, "b": nil, "bdi": nil, "bdo": nil, "big": nil,
	"blockquote": {"cite"}, "br": nil, "caption": nil, "center": nil, "cite": nil, "code": nil,
	"col": {"span"}, "colgroup": {"span"}, "dd": nil, "del": {"cite", "datetime"}, "details": {"open"}, "dfn": nil,
	"div": nil, "dl": nil, "dt": nil, "em": nil, "figcaption": nil, "figure": nil,
	"font": {"color", "face", "size"}, "footer": nil,
	"h1": nil, "h2": nil, "h3": nil, "h4": nil, "h5": nil, "h6": nil, "header": nil, "hr": nil, "i": nil,
	"img": {"src", "srcset", "sizes", "alt", "loading", "decoding"},
	"ins": {"cite", "datetime"}, "kbd": nil, "li": {"value"}, "main": nil, "mark": nil, "nav": nil,
	"ol": {"start", "type", "reversed"}, "p": nil, "picture": nil, "pre": nil, "q": {"cite"}, "s": nil, "samp": nil,
	"section": nil, "small": nil, "source": {"src", "srcset", "sizes", "type", "media"}, "span": nil,
	"strike": nil, "strong": nil, "sub": nil, "summary": nil, "sup": nil,
	"table": {"border", "cellpadding", "cellspacing"}, "tbody": nil, "td": {"colspan", "rowspan", "headers"},
	"tfoot": nil, "th": {"colspan", "rowspan", "headers", "scope"}, "thead": nil, "time": {"datetime"}, "tr": nil,
	"tt": nil, "u": nil, "ul": {"type"}, "var": nil, "wbr": nil,
	"audio": {"src", "controls", "loop", "muted", "preload"},
	"video": {"src", "controls", "loop", "muted", "preload", "poster", "playsinline", "autoplay"},
}

var globalAttributes = []string{
	"class", "id", "title", "lang", "dir", "style", "role", "align", "valign", "width", "height", "bgcolor", "nowrap",
}

// droppedTags disappear with what is in them; other unknown tags leave their text.
var droppedTags = map[string]bool{
	"script": true, "style": true, "iframe": true, "object": true, "embed": true, "applet": true, "template": true,
	"noscript": true, "noembed": true, "noframes": true, "svg": true, "math": true, "textarea": true, "select": true,
	"title": true, "xmp": true, "plaintext": true, "head": true, "frameset": true,
}

var voidTags = map[string]bool{"br": true, "col": true, "hr": true, "img": true, "source": true, "wbr": true}

// maxHTMLDepth is far above what people write and keeps the recursion small.
const maxHTMLDepth = 200

var (
	textEscapes      = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\u00a0", "&nbsp;")
	attributeEscapes = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "\u00a0", "&nbsp;")
)

// HTML keeps formatting, links, images and tables, and drops all that can run
// code. The result is written again from the parsed tree, never copied from the
// input, so that a browser cannot read it in another way.
func HTML(input string) string {
	if !strings.Contains(input, "<") {
		return input
	}

	nodes, err := html.ParseFragment(strings.NewReader(input), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return textEscapes.Replace(input)
	}

	var out strings.Builder
	for _, node := range nodes {
		writeNode(&out, node, 0)
	}

	return out.String()
}

func writeNode(out *strings.Builder, node *html.Node, depth int) {
	if depth > maxHTMLDepth {
		return
	}
	if node.Type == html.TextNode {
		_, _ = textEscapes.WriteString(out, node.Data)
		return
	}
	if node.Type != html.ElementNode || node.Namespace != "" || droppedTags[node.Data] {
		return
	}

	attributes, allowed := allowedTags[node.Data]
	if allowed {
		out.WriteString("<" + node.Data)
		for _, attribute := range node.Attr {
			writeAttribute(out, node.Data, attribute, attributes)
		}
		out.WriteString(">")
		if voidTags[node.Data] {
			return
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		writeNode(out, child, depth+1)
	}
	if allowed {
		out.WriteString("</" + node.Data + ">")
	}
}

func writeAttribute(out *strings.Builder, tag string, attribute html.Attribute, own []string) {
	name, value := attribute.Key, attribute.Val
	if attribute.Namespace != "" ||
		!slices.Contains(globalAttributes, name) && !slices.Contains(own, name) && !isAria(name) {
		return
	}

	switch name {
	case "href", "cite":
		if !safeLink(value) {
			return
		}
	case "src", "poster":
		if !safeFileURL(value) && (tag != "img" || !isImageData(value)) {
			return
		}
	case "srcset":
		if strings.Contains(value, "{") {
			return
		}
	case "style":
		if value = declarations(value, safeImageURL); value == "" {
			return
		}
	}
	out.WriteString(" " + name + `="`)
	_, _ = attributeEscapes.WriteString(out, value)
	out.WriteString(`"`)
}

// isAria is strict, because the parser accepts almost any character in a name.
func isAria(name string) bool {
	rest, found := strings.CutPrefix(name, "aria-")
	return found && rest != "" && strings.Trim(rest, "abcdefghijklmnopqrstuvwxyz") == ""
}
