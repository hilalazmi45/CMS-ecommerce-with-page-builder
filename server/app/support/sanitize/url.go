package sanitize

import (
	"slices"
	"strings"
)

var (
	linkSchemes = []string{"http", "https", "mailto", "tel", "sms", "whatsapp"}
	fileSchemes = []string{"http", "https"}
)

// scheme reads the scheme as a browser does, which skips spaces and control
// characters. It is empty for a relative address.
func scheme(address string) (name string, ok bool) {
	compact := compact(address)
	end := strings.IndexAny(compact, ":/?#\\")
	if end < 0 {
		end = len(compact)
	}
	// A dynamic tag such as {page.title} could turn into any scheme.
	if strings.Contains(compact[:end], "{") {
		return "", false
	}
	if end == len(compact) || compact[end] != ':' {
		return "", true
	}

	return strings.ToLower(compact[:end]), true
}

func compact(address string) string {
	return strings.Map(func(r rune) rune {
		if r <= ' ' || r == 0x7f {
			return -1
		}
		return r
	}, address)
}

// isOwnPath refuses //host, which is another site.
func isOwnPath(address string) bool {
	name, ok := scheme(address)
	return ok && name == "" && !strings.HasPrefix(strings.ReplaceAll(compact(address), "\\", "/"), "//")
}

func safeLink(address string) bool {
	name, ok := scheme(address)
	return ok && (name == "" || slices.Contains(linkSchemes, name))
}

func safeFileURL(address string) bool {
	name, ok := scheme(address)
	return ok && (name == "" || slices.Contains(fileSchemes, name))
}

func safeImageURL(address string) bool { return safeFileURL(address) || isImageData(address) }

func isImageData(address string) bool {
	address = strings.ToLower(strings.TrimSpace(address))
	return strings.HasPrefix(address, "data:image/")
}
