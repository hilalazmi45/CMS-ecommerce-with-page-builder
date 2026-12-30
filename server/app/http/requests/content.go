package requests

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/support"
)

// Page validates the CMS page form; pageID is 0 for a new page.
func Page(ctx contractshttp.Context, pageID uint64) (map[string]any, error) {
	var form struct {
		Title           string  `form:"title"`
		Slug            *string `form:"slug"`
		Status          string  `form:"status"`
		Template        *string `form:"template"`
		MetaTitle       *string `form:"meta_title"`
		MetaDescription *string `form:"meta_description"`
	}
	if err := validate(ctx, map[string]string{
		"title":            nameRule,
		"slug":             optionalSlug + uniqueExcept("cms_pages", "slug", pageID),
		"status":           "required|in:draft,published,archived",
		"template":         "nullable|string|max:255",
		"meta_title":       "nullable|string|max:255",
		"meta_description": "nullable|string|max:500",
	}, &form); err != nil {
		return nil, err
	}
	values := columns(ctx, form)
	if form.Template == nil {
		delete(values, "template")
	}

	return values, withSlug(values, form.Title, pageID == 0)
}

type BuilderContent struct {
	Content support.JSON
	Publish bool
	Label   *string
}

const (
	contentRule    = "required|array"
	schemaRule     = "required|integer"
	componentsRule = "present|array"
	labelRule      = "nullable|string|max:100"
)

// Content validates what the page builder saves.
func Content(ctx contractshttp.Context) (BuilderContent, error) {
	return builderContent(ctx, componentsRule)
}

// PageContent is for the older address that refuses an empty page.
func PageContent(ctx contractshttp.Context) (BuilderContent, error) {
	return builderContent(ctx, "required|array")
}

func builderContent(ctx contractshttp.Context, components string) (BuilderContent, error) {
	var form struct {
		Content any     `form:"content"`
		Publish bool    `form:"publish"`
		Label   *string `form:"label"`
	}
	if err := validate(ctx, map[string]string{
		"content": contentRule, "content.schemaVersion": schemaRule, "content.components": components,
		"publish": "true_or_false", "label": labelRule,
	}, &form); err != nil {
		return BuilderContent{}, err
	}
	content, err := cleanContent(form.Content)

	return BuilderContent{Content: content, Publish: form.Publish, Label: form.Label}, err
}

type SavedTemplate struct {
	Name     string `form:"name"`
	Type     string `form:"type"`
	Content  any    `form:"content"`
	IsGlobal bool   `form:"is_global"`
}

// Template validates a part of a page that an editor keeps for later use.
func Template(ctx contractshttp.Context) (form SavedTemplate, content support.JSON, err error) {
	if err = validate(ctx, map[string]string{
		"name": "required|string|max:120", "type": "required|string|in:section,page,header,footer",
		"content": contentRule, "content.schemaVersion": schemaRule, "content.components": componentsRule + "|max:500",
		"is_global": "true_or_false",
	}, &form); err != nil {
		return form, nil, err
	}
	content, err = cleanContent(form.Content)

	return form, content, err
}

// cleanContent keeps only the parts of the content that the page builder reads,
// without anything that could run in a visitor's browser.
func cleanContent(value any) (support.JSON, error) {
	sent, _ := value.(map[string]any)
	if problems := pagebuilder.CheckSchema(sent); len(problems) > 0 {
		return nil, Failures{"content": problems[0]}
	}
	content, err := support.Encode(map[string]any{"schemaVersion": sent["schemaVersion"], "components": sent["components"]})
	if err != nil {
		return nil, err
	}

	return pagebuilder.Clean(content)
}

// Conditions validates where a theme template shows.
func Conditions(ctx contractshttp.Context) ([]pagebuilder.Condition, error) {
	var form struct {
		Conditions []pagebuilder.Condition `form:"conditions"`
	}
	err := validate(ctx, map[string]string{
		"conditions":        "required|" + listLimit,
		"conditions.*.mode": "required|string|in:include,exclude",
		"conditions.*.rule": `required|string|max:120|` +
			`regex:^(entire_site|front_page|e404|(singular|archive):(product|cms_page|product_category|product_brand)(:\d+)?)$`,
	}, &form)

	return form.Conditions, err
}

// RevisionID validates which revision to bring back.
func RevisionID(ctx contractshttp.Context) (uint64, error) {
	var form struct {
		ID uint64 `form:"revision_id"`
	}
	err := validate(ctx, map[string]string{"revision_id": "required|integer"}, &form)

	return form.ID, err
}
