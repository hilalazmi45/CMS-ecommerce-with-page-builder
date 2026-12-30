// Package sanitize removes active content from text that people type or upload
// and that browsers later run as HTML, CSS or SVG.
package sanitize

import (
	"regexp"
	"strings"
)

var (
	property = regexp.MustCompile(`^-{0,2}[A-Za-z][A-Za-z0-9-]*$`)
	// Old browsers run code from these.
	activeProperty = regexp.MustCompile(`(?i)^(behaviou?r|-?moz-?binding)$`)
	activeFunction = regexp.MustCompile(`(?i)expression$`)
	urlFunction    = regexp.MustCompile(`(?i)url$`)
	// The functions here take an address without url().
	activeRule = regexp.MustCompile(`(?i)@(import|charset|namespace)|javascript:|vbscript:|(^|[^\w-])behaviou?r\s*:|-moz-binding|(image-set|image|src)\(`)
	quoted     = regexp.MustCompile(`^([^\\<\n\r\f]|\\[0-9A-Fa-f])*$`)
)

// CSSProperty accepts a property name as CSS or React writes it.
func CSSProperty(name string) bool {
	return property.MatchString(name) && !activeProperty.MatchString(name)
}

// CSSValue accepts one property value that cannot end its declaration.
func CSSValue(value string) bool { return cssValue(value, safeImageURL) }

func cssValue(value string, allowed func(string) bool) bool {
	value = strings.TrimSuffix(strings.TrimSpace(value), "!important")
	return scanCSS(value, ";{}@!", allowed)
}

// declarations keeps the safe part of a style attribute.
func declarations(style string, allowed func(string) bool) string {
	var kept []string
	all := true
	for _, declaration := range splitCSS(style) {
		name, value, found := strings.Cut(declaration, ":")
		if found && CSSProperty(strings.TrimSpace(name)) && cssValue(value, allowed) {
			kept = append(kept, strings.TrimSpace(declaration))
		} else if strings.TrimSpace(declaration) != "" {
			all = false
		}
	}
	if all {
		return style
	}

	return strings.Join(kept, "; ")
}

// splitCSS cuts at each semicolon outside quotes and brackets.
func splitCSS(style string) []string {
	var parts []string
	start, depth := 0, 0
	var quote byte
	for i := range len(style) {
		switch c := style[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == ';' && depth <= 0:
			parts = append(parts, style[start:i])
			start = i + 1
		}
	}

	return append(parts, style[start:])
}

// Stylesheet keeps the safe rules of a stylesheet. Images may only come from
// this site, whose address is siteURL.
func Stylesheet(css, siteURL string) string {
	return stylesheet(css, func(address string) bool {
		return isOwnPath(address) || isImageData(address) || strings.HasPrefix(address, siteURL+"/")
	})
}

func stylesheet(css string, allowed func(string) bool) string {
	var kept strings.Builder
	all := true
	rest := css
	for strings.TrimSpace(rest) != "" {
		rule, after, complete := nextRule(rest)
		if complete && !activeRule.MatchString(withoutComments(rule)) && scanCSS(withoutComments(rule), "", allowed) {
			kept.WriteString(rule)
		} else {
			all = false
		}
		rest = after
	}
	if all {
		return css
	}

	return strings.TrimSpace(kept.String())
}

// nextRule cuts the first rule, with its block, off a stylesheet. A rule without
// a complete block is not complete.
func nextRule(css string) (rule, rest string, complete bool) {
	depth := 0
	var quote byte
	for i := 0; i < len(css); i++ {
		c := css[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else if c == '{' || c == '}' {
				// The page adds its scope at every brace, also inside quotes.
				return css, "", false
			}
		case c == '"' || c == '\'':
			quote = c
		case strings.HasPrefix(css[i:], "/*"):
			end := strings.Index(css[i+2:], "*/")
			if end < 0 || strings.ContainsAny(css[i+2:i+2+end], "{}") {
				return css, "", false
			}
			i += end + 3
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth <= 0 {
				return css[:i+1], css[i+1:], depth == 0
			}
		case c == ';' && depth == 0:
			return css[:i+1], css[i+1:], false
		}
	}

	return css, "", false
}

func withoutComments(css string) string {
	var out strings.Builder
	for {
		before, after, found := strings.Cut(css, "/*")
		out.WriteString(before)
		if !found {
			return out.String()
		}
		_, css, found = strings.Cut(after, "*/")
		if !found {
			return out.String()
		}
		out.WriteByte(' ')
	}
}

// scanCSS refuses the forbidden characters outside quotes and url(), escapes,
// tags, comments, unfinished quotes or brackets, and addresses allowed refuses.
func scanCSS(css, forbidden string, allowed func(string) bool) bool {
	depth := 0
	for i := 0; i < len(css); i++ {
		c := css[i]
		switch {
		case c == '\\' || c == '<' || c < ' ' && c != '\t' && c != '\n' && c != '\r':
			return false
		case c == '"' || c == '\'':
			end := strings.IndexByte(css[i+1:], c)
			if end < 0 || !quoted.MatchString(css[i+1:i+1+end]) {
				return false
			}
			i += end + 1
		case c == '(':
			before := css[:i]
			if activeFunction.MatchString(before) {
				return false
			}
			if urlFunction.MatchString(before) {
				length, address, ok := cssURL(css[i+1:])
				if !ok || !allowed(address) {
					return false
				}
				i += length
				continue
			}
			depth++
		case c == ')':
			if depth--; depth < 0 {
				return false
			}
		case strings.HasPrefix(css[i:], "/*"), strings.IndexByte(forbidden, c) >= 0:
			return false
		}
	}

	return depth == 0
}

// cssURL reads what follows "url(" and returns the length up to its bracket.
func cssURL(css string) (length int, address string, ok bool) {
	trimmed := strings.TrimLeft(css, " \t\n\r")
	skipped := len(css) - len(trimmed)
	if trimmed == "" {
		return 0, "", false
	}

	if quote := trimmed[0]; quote == '"' || quote == '\'' {
		end := strings.IndexByte(trimmed[1:], quote)
		if end < 0 {
			return 0, "", false
		}
		address = trimmed[1 : 1+end]
		after := strings.TrimLeft(trimmed[end+2:], " \t\n\r")
		if !strings.HasPrefix(after, ")") {
			return 0, "", false
		}
		length = len(css) - len(after) + 1
	} else {
		end := strings.IndexByte(trimmed, ')')
		if end < 0 {
			return 0, "", false
		}
		address = strings.TrimSpace(trimmed[:end])
		if strings.ContainsAny(address, "\"'( \t\n\r;{}") {
			return 0, "", false
		}
		length = skipped + end + 1
	}

	return length, address, !strings.ContainsAny(address, "\\<\n\r\f")
}
