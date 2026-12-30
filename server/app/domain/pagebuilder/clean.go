package pagebuilder

import (
	"bytes"
	"encoding/json"
	"reflect"
	"regexp"

	"visual-commerce/app/support"
	"visual-commerce/app/support/sanitize"
)

var (
	componentID   = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	notComponent  = regexp.MustCompile(`[^A-Za-z0-9_-]+`)
	columnsLayout = []string{"template", "customTemplate", "gap"}
)

// Clean removes from builder content what could run code or break out of its
// style rule in a visitor's browser. Content that is already clean comes back
// as it was stored, byte for byte.
func Clean(content support.JSON) (support.JSON, error) {
	if len(content) == 0 {
		return content, nil
	}

	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return nil, err
	}
	if !clean(decoded, support.AppURL()) {
		return content, nil
	}

	return json.Marshal(decoded)
}

// clean changes the decoded content in place and tells whether it did.
func clean(content any, siteURL string) bool {
	object, _ := content.(map[string]any)
	return cleanAll(object["components"], siteURL)
}

func cleanAll(components any, siteURL string) (changed bool) {
	switch list := components.(type) {
	case []any:
		for _, component := range list {
			changed = cleanComponent(component, siteURL) || changed
		}
	case map[string]any:
		for _, component := range list {
			changed = cleanComponent(component, siteURL) || changed
		}
	}

	return changed
}

func cleanComponent(value any, siteURL string) bool {
	component, ok := value.(map[string]any)
	if !ok {
		return false
	}

	changed := cleanAll(component["children"], siteURL)
	set := func(object map[string]any, name string, to any) {
		if !reflect.DeepEqual(object[name], to) {
			object[name], changed = to, true
		}
	}
	drop := func(object map[string]any, name string) {
		delete(object, name)
		changed = true
	}

	// The page writes the id into class names inside <style>.
	switch id := component["id"].(type) {
	case string:
		if !componentID.MatchString(id) {
			set(component, "id", "c"+notComponent.ReplaceAllString(id, "-"))
		}
	case []any, map[string]any:
		set(component, "id", "component")
	}

	settings, _ := component["settings"].(map[string]any)
	if css, sent := settings["_customCss"]; sent && css != nil {
		if text, isText := css.(string); isText {
			set(settings, "_customCss", sanitize.Stylesheet(text, siteURL))
		} else {
			drop(settings, "_customCss")
		}
	}
	switch component["type"] {
	case "text":
		if text, isText := settings["text"].(string); isText {
			set(settings, "text", sanitize.HTML(text))
		} else if settings["text"] != nil {
			drop(settings, "text")
		}
	case "columns":
		for _, name := range columnsLayout {
			if value, sent := settings[name]; sent && !safeStyle(value) {
				drop(settings, name)
			}
		}
	}

	cleanStyles(component["styles"], drop)

	return changed
}

func cleanStyles(value any, drop func(map[string]any, string)) {
	styles, _ := value.(map[string]any)
	for device, value := range styles {
		switch declarations := value.(type) {
		case map[string]any:
			for name, value := range declarations {
				if !sanitize.CSSProperty(name) || !safeStyle(value) {
					drop(declarations, name)
				}
			}
		case string:
			drop(styles, device)
		case []any:
			// PHP stores an empty object as [].
			if len(declarations) > 0 {
				drop(styles, device)
			}
		}
	}
}

// safeStyle refuses lists and objects, which the page would turn into text.
func safeStyle(value any) bool {
	switch v := value.(type) {
	case string:
		return sanitize.CSSValue(v)
	case []any, map[string]any:
		return false
	}

	return true
}
