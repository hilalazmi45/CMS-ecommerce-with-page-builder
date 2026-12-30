package admin

import (
	"errors"
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/support"
)

type documentResource struct {
	Type         string       `json:"type"`
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	Content      support.JSON `json:"content"`
	SaveURL      string       `json:"saveUrl"`
	RevisionsURL string       `json:"revisionsUrl"`
	RestoreURL   string       `json:"restoreUrl"`
	BackURL      string       `json:"backUrl"`
}

func EditDocument(ctx contractshttp.Context) contractshttp.Response {
	document, response := targetDocument(ctx)
	if response != nil {
		return response
	}
	content, err := pagebuilder.Own(document.Content)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	admin := support.AppURL() + "/admin/"
	address := admin + "builder/" + document.Type + "/" + document.Ulid

	return render(ctx, "Admin/PageBuilder/Editor", inertia.Props{"document": documentResource{
		Type: document.Type, ID: document.Ulid, Title: document.Title, Content: content,
		SaveURL: address + "/save", RevisionsURL: address + "/revisions", RestoreURL: address + "/restore",
		BackURL: admin + listOf(document),
	}})
}

// listOf is the page from which staff open this type of document.
func listOf(document *pagebuilder.Document) string {
	switch {
	case document.IsTheme():
		return "theme-templates"
	case document.Type == "category":
		return "product-categories"
	case document.Type == "brand":
		return "product-brands"
	}

	return "cms-pages"
}

func SaveDocument(ctx contractshttp.Context) contractshttp.Response {
	document, response := targetDocument(ctx)
	if response != nil {
		return response
	}
	input, err := requests.Content(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}
	revision, err := pagebuilder.SaveDocument(
		ctx.Request().Origin().Context(), source(ctx), document, input.Content, input.Label, input.Publish,
	)
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return ctx.Response().Success().Json(map[string]any{
		"ok": true, "revision_id": revision.ID, "saved_at": revision.CreatedAt,
	})
}

func ListRevisions(ctx contractshttp.Context) contractshttp.Response {
	document, response := targetDocument(ctx)
	if response != nil {
		return response
	}
	revisions, err := document.Revisions(ctx.Request().Origin().Context())
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return ctx.Response().Success().Json(map[string]any{"revisions": revisions})
}

func RestoreRevision(ctx contractshttp.Context) contractshttp.Response {
	document, response := targetDocument(ctx)
	if response != nil {
		return response
	}
	id, err := requests.RevisionID(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}
	revision, err := pagebuilder.Restore(ctx.Request().Origin().Context(), source(ctx), document, id)
	if errors.Is(err, support.ErrNotFound) {
		return inertia.NotFound(ctx)
	}
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return ctx.Response().Success().Json(map[string]any{"ok": true, "content": revision.Content})
}

// targetDocument loads the document in the URL, if the user may edit it.
func targetDocument(ctx contractshttp.Context) (*pagebuilder.Document, contractshttp.Response) {
	request := ctx.Request()
	document, err := pagebuilder.FindDocument(request.Origin().Context(), request.Route("type"), request.Route("ulid"))
	if errors.Is(err, support.ErrNotFound) {
		return nil, inertia.NotFound(ctx)
	}
	if err != nil {
		return nil, inertia.Fail(ctx, err)
	}

	ability := identity.CmsPageUpdate
	if document.Type == "category" || document.Type == "brand" {
		ability = identity.ProductManageCategories
	}
	if !auth.User(ctx).Can(ability) {
		return nil, inertia.Forbidden(ctx)
	}

	return document, nil
}

func ListSavedTemplates(ctx contractshttp.Context) contractshttp.Response {
	actor := auth.User(ctx)
	if !actor.Can(identity.SettingUpdate) {
		return inertia.Forbidden(ctx)
	}
	templates, err := pagebuilder.SavedTemplates(ctx.Request().Origin().Context(), actor.User.ID)
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return ctx.Response().Success().Json(map[string]any{"templates": templates})
}

func CreateSavedTemplate(ctx contractshttp.Context) contractshttp.Response {
	actor := auth.User(ctx)
	if !actor.Can(identity.SettingUpdate) {
		return inertia.Forbidden(ctx)
	}
	input, content, err := requests.Template(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}
	template := &pagebuilder.SavedTemplate{
		Name: input.Name, Type: input.Type, Content: content, IsGlobal: input.IsGlobal, CreatedBy: &actor.User.ID,
	}
	if err := pagebuilder.SaveTemplate(ctx.Request().Origin().Context(), template); err != nil {
		return inertia.Fail(ctx, err)
	}

	return ctx.Response().Json(http.StatusCreated, map[string]any{"ok": true, "ulid": template.Ulid, "name": template.Name})
}

func DeleteSavedTemplate(ctx contractshttp.Context) contractshttp.Response {
	template, response := target(ctx, "template", pagebuilder.FindSavedTemplate)
	if response != nil {
		return response
	}
	actor := auth.User(ctx)
	if !actor.Can(identity.SettingUpdate) {
		return inertia.Forbidden(ctx)
	}
	if !actor.IsSuperAdmin() && (template.CreatedBy == nil || *template.CreatedBy != actor.User.ID) {
		return inertia.Refusal(ctx, http.StatusForbidden, "You may only delete your own templates.")
	}
	if err := pagebuilder.DeleteSavedTemplate(ctx.Request().Origin().Context(), template); err != nil {
		return inertia.Fail(ctx, err)
	}

	return ctx.Response().Success().Json(map[string]any{"ok": true})
}

type themeTemplateResource struct {
	Ulid                string       `json:"ulid"`
	Name                string       `json:"name"`
	Type                string       `json:"type"`
	IsActive            bool         `json:"is_active"`
	Conditions          support.JSON `json:"conditions"`
	UpdateConditionsURL string       `json:"updateConditionsUrl"`
	EditURL             string       `json:"editUrl"`
}

func ListThemeTemplates(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.CmsPageUpdate) {
		return inertia.Forbidden(ctx)
	}
	templates, err := pagebuilder.ThemeTemplates(ctx.Request().Origin().Context())
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	admin := support.AppURL() + "/admin/"
	resources := make([]themeTemplateResource, 0, len(templates))
	for _, template := range templates {
		conditions := template.Conditions
		if len(conditions) == 0 || string(conditions) == "null" {
			conditions = support.JSON("[]")
		}
		resources = append(resources, themeTemplateResource{
			Ulid: template.Ulid, Name: template.Name, Type: template.Type, IsActive: template.IsActive, Conditions: conditions,
			UpdateConditionsURL: admin + "theme-templates/" + template.Ulid + "/conditions",
			EditURL:             admin + "builder/" + template.Type + "/" + template.Ulid + "/edit",
		})
	}

	return render(ctx, "Admin/ThemeTemplates/Index", inertia.Props{"templates": resources})
}

func UpdateConditions(ctx contractshttp.Context) contractshttp.Response {
	template, response := target(ctx, "template", pagebuilder.FindThemeTemplate)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.CmsPageUpdate) {
		return inertia.Forbidden(ctx)
	}
	conditions, err := requests.Conditions(ctx)
	if err != nil {
		return refuse(ctx, err)
	}
	if err := pagebuilder.SaveConditions(ctx.Request().Origin().Context(), template, conditions); err != nil {
		return inertia.Fail(ctx, err)
	}

	return done(ctx, "/admin/theme-templates", "Display conditions saved.")
}
