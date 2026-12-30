package middleware

import (
	"path"
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"
)

// passive are the files in which nothing can run.
var passive = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	".pdf": true, ".mp4": true, ".webm": true, ".mp3": true, ".wav": true,
}

// Uploads keeps an uploaded file from running anything when it is opened as a
// page. The folder can hold files from before the checks on upload.
type Uploads struct{}

func (Uploads) Signature() string { return "uploads" }

func (Uploads) Handle(ctx contractshttp.Context) {
	if !passive[strings.ToLower(path.Ext(ctx.Request().Path()))] {
		ctx.Response().Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; sandbox")
	}
	ctx.Request().Next()
}
