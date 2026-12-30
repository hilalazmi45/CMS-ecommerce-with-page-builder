package admin

import (
	"errors"
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/domain/media"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/support"
)

const mediaPerPage = 40

func ListMedia(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.MediaView) {
		return inertia.Forbidden(ctx)
	}

	var files []media.File
	filter := media.Filter{Collection: query(ctx, "collection"), Search: query(ctx, "search")}
	current, total, err := support.Paginate(ctx, media.Files(ctx.Request().Origin().Context(), filter), mediaPerPage, &files)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	var collection *string
	if filter.Collection != "" {
		collection = &filter.Collection
	}

	return render(ctx, "Admin/Media/Index", inertia.Props{
		"media":      support.NewPage(ctx, files, current, mediaPerPage, total),
		"collection": collection,
	})
}

func UploadMedia(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.MediaCreate) {
		return inertia.Forbidden(ctx)
	}
	upload, err := requests.Upload(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}
	file, err := media.Store(ctx.Request().Origin().Context(), source(ctx), upload)
	if errors.Is(err, media.ErrType) {
		return inertia.Refuse(ctx, requests.ErrUploadType)
	}
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return ctx.Response().Json(http.StatusCreated, map[string]any{"media": struct {
		*media.File
		URL string `json:"url"`
	}{file, file.URL(support.AppURL())}})
}

func DeleteMedia(ctx contractshttp.Context) contractshttp.Response {
	file, response := target(ctx, "media", media.Find)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.MediaDelete) {
		return inertia.Forbidden(ctx)
	}
	if err := media.Delete(ctx.Request().Origin().Context(), source(ctx), file); err != nil {
		return inertia.Fail(ctx, err)
	}

	return done(ctx, "/admin/media", "Media deleted.")
}
