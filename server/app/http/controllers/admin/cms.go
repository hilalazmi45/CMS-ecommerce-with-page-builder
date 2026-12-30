package admin

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/cms"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/support"
)

const cmsPagesPerPage = 20

func ListPages(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.CmsPageViewAny) {
		return inertia.Forbidden(ctx)
	}

	var pages []cms.Page
	current, total, err := support.Paginate(ctx, cms.Pages(ctx.Request().Origin().Context(), cms.Filter{
		Status: query(ctx, "status"), Search: query(ctx, "search"),
	}), cmsPagesPerPage, &pages)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	items := make([]cms.ListItem, 0, len(pages))
	for i := range pages {
		items = append(items, cms.NewListItem(&pages[i]))
	}

	return render(ctx, "Admin/CmsPages/Index", inertia.Props{
		"pages":   support.NewPage(ctx, items, current, cmsPagesPerPage, total),
		"filters": filters(ctx, "status", "search"),
	})
}

func NewPage(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.CmsPageCreate) {
		return inertia.Forbidden(ctx)
	}

	return render(ctx, "Admin/CmsPages/Form", inertia.Props{})
}

func CreatePage(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.CmsPageCreate) {
		return inertia.Forbidden(ctx)
	}
	page := &cms.Page{}
	if err := savePage(ctx, page); err != nil {
		return refuse(ctx, err)
	}

	return done(ctx, "/admin/cms-pages/"+page.Ulid+"/edit", "Page created. Open the builder to add content.")
}

func EditPage(ctx contractshttp.Context) contractshttp.Response {
	page, response := target(ctx, "page", cms.Find)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.CmsPageUpdate) {
		return inertia.Forbidden(ctx)
	}
	revision, err := cms.LatestRevision(ctx.Request().Origin().Context(), page.ID)
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return render(ctx, "Admin/CmsPages/Form", inertia.Props{
		"page": cms.FormResource{ListItem: cms.NewListItem(page), LatestRevision: revision},
	})
}

func UpdatePage(ctx contractshttp.Context) contractshttp.Response {
	page, response := target(ctx, "page", cms.Find)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.CmsPageUpdate) {
		return inertia.Forbidden(ctx)
	}
	if err := savePage(ctx, page); err != nil {
		return refuse(ctx, err)
	}

	return doneHere(ctx, "Page updated.")
}

func savePage(ctx contractshttp.Context, page *cms.Page) error {
	values, err := requests.Page(ctx, page.ID)
	if err != nil {
		return err
	}
	if err := cms.Save(ctx.Request().Origin().Context(), source(ctx), page, values); err != nil {
		return requests.Taken(err, "slug")
	}

	return nil
}

func SavePageContent(ctx contractshttp.Context) contractshttp.Response {
	page, response := target(ctx, "page", cms.Find)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.CmsPageUpdate) {
		return inertia.Forbidden(ctx)
	}
	input, err := requests.PageContent(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}
	if err := cms.SaveContent(ctx.Request().Origin().Context(), source(ctx), page, input.Content, input.Publish); err != nil {
		return inertia.Fail(ctx, err)
	}

	return ctx.Response().Success().Json(map[string]any{"ok": true})
}

func DeletePage(ctx contractshttp.Context) contractshttp.Response {
	page, response := target(ctx, "page", cms.Find)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.CmsPageDelete) {
		return inertia.Forbidden(ctx)
	}
	if err := cms.Delete(ctx.Request().Origin().Context(), source(ctx), page); err != nil {
		return inertia.Fail(ctx, err)
	}

	return done(ctx, "/admin/cms-pages", "Page deleted.")
}
