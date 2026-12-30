package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/support"
	"visual-commerce/app/support/sanitize"
)

const (
	class             = `App\Domain\Media\Models\Media`
	defaultCollection = "default"
	svgType           = "image/svg+xml"
)

// extensions maps each type that may be uploaded to the ending that its file
// gets. The ending that the visitor sent is never used, because the web server
// chooses the content type by it.
var extensions = map[string]string{
	"image/jpeg": "jpg", "image/png": "png", "image/gif": "gif", "image/webp": "webp", svgType: "svg",
	"application/pdf": "pdf", "video/mp4": "mp4", "video/webm": "webm", "audio/mpeg": "mp3", "audio/wav": "wav",
}

// ErrType is for a file whose content is not one of the allowed types.
var ErrType = errors.New("this type of file is not allowed")

type Upload struct {
	Name       string
	Content    []byte
	Collection *string
	Alt, Title *string
}

// Store checks the file by its content, writes it to the public disk with smaller
// pictures for the pages, and adds its row.
func Store(ctx context.Context, source activity.Source, upload Upload) (*File, error) {
	mimeType, extension := detect(upload.Content)
	if extension == "" {
		return nil, ErrType
	}
	content := upload.Content
	if mimeType == svgType {
		var err error
		if content, err = sanitize.SVG(content); err != nil {
			return nil, ErrType
		}
	}

	root, err := openRoot()
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	collection := defaultCollection
	if upload.Collection != nil {
		collection = *upload.Collection
	}
	name := path.Join(collection, time.Now().UTC().Format("2006/01"), support.NewULID()+"."+extension)
	written, err := write(root, name, content)
	if err != nil {
		return nil, err
	}

	file := &File{
		Ulid: support.NewULID(), Disk: "public", Path: name, FileName: upload.Name, MimeType: mimeType, Extension: extension,
		Size: uint64(len(content)), Alt: upload.Alt, Title: upload.Title, Collection: &collection, UploadedBy: &source.UserID,
		CreatedAt: support.Now(), UpdatedAt: support.Now(),
	}
	if size, _, err := image.DecodeConfig(bytes.NewReader(content)); err == nil {
		width, height := uint(size.Width), uint(size.Height)
		file.Width, file.Height = &width, &height
	}
	// A picture without its smaller copies still works, so an error only goes to the log.
	variants, err := writeVariants(root, file, content)
	if err != nil {
		facades.Log().WithContext(ctx).Warningf("media: no smaller copies of %s: %v", name, err)
	}
	for _, variant := range variants {
		written = append(written, variant.path)
	}
	if file.Srcset, err = srcset(file, variants); err != nil {
		return nil, err
	}

	err = facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if err := tx.Create(file); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: "media", Action: "uploaded", EntityType: class, EntityID: file.ID,
			New: map[string]any{"file_name": file.FileName, "collection": file.Collection},
		})
	})
	if err != nil {
		for _, name := range written {
			_ = root.Remove(name)
		}
		return nil, err
	}

	return file, nil
}

// detect names the type by the first bytes of the file, and "" for one that is
// not allowed.
func detect(content []byte) (mimeType, extension string) {
	first := mimetype.Detect(content)
	for found := first; found != nil; found = found.Parent() {
		for allowed, extension := range extensions {
			if found.Is(allowed) {
				return allowed, extension
			}
		}
	}
	// A drawing that begins with a byte order mark or a DOCTYPE counts as plain text.
	if first.Is("text/plain") || first.Is("text/xml") {
		if _, err := sanitize.SVG(content); err == nil {
			return svgType, extensions[svgType]
		}
	}

	return "", ""
}

// openRoot opens the folder of the public disk. Nothing outside it can be
// reached through the result, whatever the name of a file.
func openRoot() (*os.Root, error) {
	folder := facades.Config().GetString("media.root")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}

	return os.OpenRoot(folder)
}

func write(root *os.Root, name string, content []byte) ([]string, error) {
	local := filepath.FromSlash(name)
	if err := root.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return nil, err
	}

	return []string{local}, root.WriteFile(local, content, 0o644)
}

func srcset(file *File, variants []variant) (support.JSON, error) {
	if len(variants) == 0 {
		return nil, nil
	}
	appURL := support.AppURL()
	addresses := support.Object{{Key: "original", Value: file.URL(appURL)}}
	for _, variant := range variants {
		addresses = append(addresses, support.Pair{Key: variant.key, Value: (&File{Path: variant.path}).URL(appURL)})
	}

	return json.Marshal(addresses)
}

type Filter struct{ Collection, Search string }

// Files is the media library, newest first.
func Files(ctx context.Context, filter Filter) orm.Query {
	q := facades.Orm().WithContext(ctx).Query().OrderByDesc("created_at").OrderByDesc("id")
	if filter.Collection != "" {
		q = q.Where("collection", filter.Collection)
	}
	if filter.Search != "" {
		q = q.Where("file_name LIKE ?", "%"+filter.Search+"%")
	}

	return q
}

func Find(ctx context.Context, ulid string) (*File, error) {
	var file File
	err := facades.Orm().WithContext(ctx).Query().Where("ulid", ulid).FirstOrFail(&file)

	return &file, support.Found(err)
}

// Delete takes the file off the site and keeps its row, which products still name.
func Delete(ctx context.Context, source activity.Source, file *File) error {
	err := facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if _, err := tx.Where("id", file.ID).Delete(&File{}); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: "media", Action: "deleted", EntityType: class, EntityID: file.ID, Old: map[string]any{"file_name": file.FileName},
		})
	})
	if err != nil || strings.HasPrefix(file.Path, "http://") || strings.HasPrefix(file.Path, "https://") {
		return err
	}

	root, err := openRoot()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.Remove(filepath.FromSlash(file.Path)); err != nil && !errors.Is(err, os.ErrNotExist) {
		facades.Log().WithContext(ctx).Warningf("media: %s stays on the disk: %v", file.Path, err)
	}

	return nil
}
