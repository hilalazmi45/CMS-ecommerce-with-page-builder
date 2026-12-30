package requests

import (
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/media"
)

const (
	maxUploadKilobytes = 20480
	wrongUploadType    = "The file field must be a file of type: jpg, jpeg, png, gif, webp, svg, pdf, mp4, webm, mp3, wav."
	// collectionRule refuses "..", because the collection is a folder on the disk.
	collectionRule = `nullable|string|max:100|regex:^[\pL\pN_-][\pL\pN _.-]*(/[\pL\pN_-][\pL\pN _.-]*)*$`
)

// ErrUploadType is for a file that the media library refuses.
var ErrUploadType = Failures{"file": wrongUploadType}

// Upload validates a file for the media library. Its type is checked later, by
// its content.
func Upload(ctx contractshttp.Context) (media.Upload, error) {
	var form struct {
		Collection *string `form:"collection"`
		Alt        *string `form:"alt"`
		Title      *string `form:"title"`
	}
	err := validate(ctx, map[string]string{
		"collection": collectionRule, "alt": "nullable|string|max:255", "title": "nullable|string|max:255",
	}, &form)
	if err != nil {
		return media.Upload{}, err
	}

	file, header, err := ctx.Request().Origin().FormFile("file")
	if err != nil {
		return media.Upload{}, Failures{"file": "The file field is required."}
	}
	defer func() { _ = file.Close() }()
	if header.Size > maxUploadKilobytes*1024 {
		return media.Upload{}, Failures{"file": "The file field must not be greater than 20480 kilobytes."}
	}
	content, err := io.ReadAll(file)

	return media.Upload{
		Name: fileName(header.Filename), Content: content, Collection: form.Collection, Alt: form.Alt, Title: form.Title,
	}, err
}

// fileName keeps the name that staff see in the library within its column.
func fileName(name string) string {
	name = strings.ToValidUTF8(filepath.Base(strings.ReplaceAll(name, `\`, "/")), "")
	const longest = 255
	for utf8.RuneCountInString(name) > longest {
		_, size := utf8.DecodeRuneInString(name)
		name = name[size:]
	}

	return name
}
