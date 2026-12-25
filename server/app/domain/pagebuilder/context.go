package pagebuilder

import (
	"strconv"
	"strings"
)

// Context describes the storefront page being rendered, for display conditions.
type Context struct {
	Type     string
	Entity   string
	EntityID uint64
}

func FrontPage() Context { return Context{Type: "front_page"} }
func Singular(entity string, id uint64) Context {
	return Context{Type: "singular", Entity: entity, EntityID: id}
}
func Archive(entity string, id uint64) Context {
	return Context{Type: "archive", Entity: entity, EntityID: id}
}
func NotFound() Context { return Context{Type: "e404"} }

func (c Context) Matches(rule string) bool {
	switch rule {
	case "entire_site":
		return true
	case "front_page", "e404":
		return c.Type == rule
	}

	parts := strings.Split(rule, ":")
	if len(parts) < 2 || (parts[0] != "singular" && parts[0] != "archive") {
		return false
	}
	if c.Type != parts[0] || c.Entity != parts[1] {
		return false
	}
	if len(parts) < 3 || parts[2] == "" {
		return true
	}

	id, err := strconv.ParseUint(parts[2], 10, 64)

	return err == nil && id == c.EntityID
}

func specificity(rule string) int {
	switch rule {
	case "entire_site":
		return 0
	case "front_page", "e404":
		return 10
	}
	if parts := strings.Split(rule, ":"); len(parts) >= 3 && parts[2] != "" {
		return 30
	}

	return 20
}
