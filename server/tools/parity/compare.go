package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// recent is how old a value may be to count as made by this run.
	recent       = 15 * time.Minute
	ulidAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
)

// unordered lists that Laravel fills in no particular order.
var unordered = map[string]bool{"props.auth.permissions": true, "props.auth.roles": true}

var (
	ulid      = regexp.MustCompile(`\b[0-9A-HJKMNP-TV-Z]{26}\b`)
	timestamp = regexp.MustCompile(`^\d{4}-\d\d-\d\d[T ]\d\d:\d\d:\d\d(\.\d+Z)?$`)
	seconds   = regexp.MustCompile(`in \d+ seconds`)
)

func compare(php, golang *server, step step) ([]string, error) {
	want, err := php.visit(step)
	if err != nil {
		return nil, err
	}
	got, err := golang.visit(step)
	if err != nil {
		return nil, err
	}

	var differences []string
	add := func(where string, want, got any) {
		differences = append(differences, fmt.Sprintf("%s: PHP %s, Go %s", where, short(want), short(got)))
	}
	if len(want) != len(got) {
		add("answers", len(want), len(got))
	}
	for i := range min(len(want), len(got)) {
		prefix := ""
		if i > 0 {
			prefix = "after the redirect: "
		}
		if want[i].status != got[i].status {
			add(prefix+"status", want[i].status, got[i].status)
		}
		for _, name := range slices.Sorted(maps.Keys(want[i].headers)) {
			// Go may send these where PHP does not, but never the other way round.
			extra := (name == "Vary" || name == "X-RateLimit-Limit") && want[i].headers[name] == ""
			left, right := php.normal(name, want[i].headers[name]), golang.normal(name, got[i].headers[name])
			if left != right && !extra {
				add(prefix+name, left, right)
			}
		}
		if !slices.Equal(want[i].cookies, got[i].cookies) {
			add(prefix+"cookies", want[i].cookies, got[i].cookies)
		}
		walk("", php.normal("", want[i].body), golang.normal("", got[i].body), func(where string, want, got any) {
			add(prefix+where, want, got)
		})
	}
	return differences, nil
}

// normal replaces what cannot be equal: the address, and IDs and times of rows
// that this run created.
func (s *server) normal(where string, value any) any {
	switch v := value.(type) {
	case map[string]any:
		for name, item := range v {
			v[name] = s.normal(strings.TrimPrefix(where+"."+name, "."), item)
		}
	case []any:
		for i := range v {
			v[i] = s.normal(where+"."+strconv.Itoa(i), v[i])
		}
		if unordered[where] {
			slices.SortFunc(v, func(a, b any) int { return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
		}
	case float64:
		if _, port, _ := strings.Cut(strings.TrimPrefix(s.address, "http://"), ":"); where == "props.ziggy.port" && fmt.Sprint(v) == port {
			return "{port}"
		}
	case string:
		// Each server hashes the React build in its own way.
		if where == "version" {
			return "{version}"
		}
		if timestamp.MatchString(v) && isRecent(v) {
			return "{now}"
		}
		v = ulid.ReplaceAllStringFunc(v, func(id string) string {
			if time.Since(ulidTime(id)) < recent {
				return "{new ulid}"
			}
			return id
		})
		return seconds.ReplaceAllString(strings.ReplaceAll(v, s.address, "{origin}"), "in {n} seconds")
	}

	return value
}

func ulidTime(id string) time.Time {
	var milliseconds int64
	for _, letter := range id[:10] {
		milliseconds = milliseconds<<5 | int64(strings.IndexRune(ulidAlphabet, letter))
	}

	return time.UnixMilli(milliseconds)
}

func isRecent(text string) bool {
	parsed, err := time.Parse(time.DateTime, strings.Replace(text[:len(time.DateTime)], "T", " ", 1))
	return err == nil && time.Since(parsed) < recent
}

func walk(where string, want, got any, report func(string, any, any)) {
	switch expected := want.(type) {
	case map[string]any:
		actual, ok := got.(map[string]any)
		if !ok {
			break
		}
		names := maps.Clone(expected)
		maps.Copy(names, actual)
		for _, name := range slices.Sorted(maps.Keys(names)) {
			inner := strings.TrimPrefix(where+"."+name, ".")
			left, inPHP := expected[name]
			right, inGo := actual[name]
			switch {
			case !inPHP:
				report(inner, "nothing", right)
			case !inGo:
				report(inner, left, "nothing")
			default:
				walk(inner, left, right, report)
			}
		}
		return
	case []any:
		actual, ok := got.([]any)
		if !ok || len(actual) != len(expected) {
			break
		}
		for i := range expected {
			walk(where+"."+strconv.Itoa(i), expected[i], actual[i], report)
		}
		return
	}

	if fmt.Sprint(want) != fmt.Sprint(got) || fmt.Sprintf("%T", want) != fmt.Sprintf("%T", got) {
		report(where, want, got)
	}
}

// find follows names, list positions and name=value choices through JSON.
func find(value any, path []string) (any, bool) {
	if len(path) == 0 {
		return value, true
	}

	switch v := value.(type) {
	case map[string]any:
		inner, ok := v[path[0]]
		if !ok {
			return nil, false
		}
		return find(inner, path[1:])
	case []any:
		if name, wanted, isChoice := strings.Cut(path[0], "="); isChoice {
			for _, item := range v {
				if row, ok := item.(map[string]any); ok && fmt.Sprint(row[name]) == wanted {
					return find(item, path[1:])
				}
			}
			return nil, false
		}
		if i, err := strconv.Atoi(path[0]); err == nil && i >= 0 && i < len(v) {
			return find(v[i], path[1:])
		}
	}

	return nil, false
}

func short(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	const limit = 160
	if len(encoded) > limit {
		return string(encoded[:limit]) + "…"
	}

	return string(encoded)
}
