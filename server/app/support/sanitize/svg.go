package sanitize

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
)

const (
	svgSpace   = "http://www.w3.org/2000/svg"
	xlinkSpace = "http://www.w3.org/1999/xlink"
)

// ErrSVG is for a file that is not a plain SVG drawing.
var ErrSVG = errors.New("the file is not a valid SVG image")

// svgTags leaves out script and foreignObject. It also leaves out animations,
// which can write a link or an event handler after the check.
var svgTags = []string{
	"svg", "g", "a", "defs", "symbol", "use", "switch", "title", "desc", "style",
	"path", "rect", "circle", "ellipse", "line", "polyline", "polygon", "image", "text", "tspan", "textPath",
	"linearGradient", "radialGradient", "stop", "pattern", "clipPath", "mask", "marker", "filter",
	"feBlend", "feColorMatrix", "feComponentTransfer", "feComposite", "feConvolveMatrix", "feDiffuseLighting",
	"feDisplacementMap", "feDistantLight", "feDropShadow", "feFlood", "feFuncA", "feFuncB", "feFuncG", "feFuncR",
	"feGaussianBlur", "feImage", "feMerge", "feMergeNode", "feMorphology", "feOffset", "fePointLight",
	"feSpecularLighting", "feSpotLight", "feTile", "feTurbulence",
}

var (
	svgAttribute = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)
	rasterData   = regexp.MustCompile(`^data:image/(png|jpeg|jpg|gif|webp);base64,[A-Za-z0-9+/=\s]*$`)
	xmlEscapes   = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
)

// SVG writes the drawing again without anything that runs or loads something.
func SVG(input []byte) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(input))
	var out strings.Builder
	var open []string

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, ErrSVG
		}

		switch t := token.(type) {
		case xml.Directive:
			// Entities could hide text from this check.
			if bytes.ContainsRune(t, '[') {
				return nil, ErrSVG
			}
		case xml.StartElement:
			if len(open) == 0 && (t.Name.Local != "svg" || out.Len() > 0) {
				return nil, ErrSVG
			}
			if !slices.Contains(svgTags, t.Name.Local) || t.Name.Space != "" && t.Name.Space != svgSpace {
				if err := decoder.Skip(); err != nil {
					return nil, ErrSVG
				}
				continue
			}
			open = append(open, t.Name.Local)
			writeSVGTag(&out, t, len(open) == 1)
		case xml.EndElement:
			open = open[:len(open)-1]
			out.WriteString("</" + t.Name.Local + ">")
		case xml.CharData:
			if len(open) == 0 {
				continue
			}
			text := string(t)
			if open[len(open)-1] == "style" {
				text = stylesheet(text, isFragment)
			}
			_, _ = xmlEscapes.WriteString(&out, text)
		}
	}
	if out.Len() == 0 {
		return nil, ErrSVG
	}

	return []byte(out.String()), nil
}

func writeSVGTag(out *strings.Builder, tag xml.StartElement, isRoot bool) {
	out.WriteString("<" + tag.Name.Local)
	if isRoot {
		out.WriteString(` xmlns="` + svgSpace + `" xmlns:xlink="` + xlinkSpace + `"`)
	}
	for _, attribute := range tag.Attr {
		name, value := attribute.Name.Local, attribute.Value
		lower := strings.ToLower(name)
		isLink := lower == "href"
		switch {
		case attribute.Name.Space == xlinkSpace && isLink:
			name = "xlink:href"
		case attribute.Name.Space != "" || lower == "xmlns" || strings.HasPrefix(lower, "on") || !svgAttribute.MatchString(name):
			continue
		}

		switch {
		case isLink:
			if !isFragment(value) && !rasterData.MatchString(value) {
				continue
			}
		case lower == "style":
			value = declarations(value, isFragment)
		case strings.Contains(strings.ToLower(value), "url") || strings.Contains(value, `\`):
			if !cssValue(value, isFragment) {
				continue
			}
		}
		out.WriteString(" " + name + `="` + xmlEscapes.Replace(value) + `"`)
	}
	out.WriteString(">")
}

func isFragment(address string) bool { return strings.HasPrefix(strings.TrimSpace(address), "#") }
