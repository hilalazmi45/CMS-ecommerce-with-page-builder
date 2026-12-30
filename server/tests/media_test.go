package tests

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"io/fs"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"visual-commerce/app/domain/media"
)

const evilPage = "<!DOCTYPE html><html><body><script>alert(document.cookie)</script></body></html>"

func pngPicture(t *testing.T, width, height int) string {
	t.Helper()
	var out bytes.Buffer
	check(t, png.Encode(&out, image.NewRGBA(image.Rect(0, 0, width, height))))

	return out.String()
}

// upload sends a file as the media page does; contentType is what the sender claims.
func (c *client) upload(name, contentType, content string, fields map[string]string) *response {
	c.t.Helper()
	if c.cookie("XSRF-TOKEN") == "" {
		c.get("/login")
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for field, value := range fields {
		check(c.t, form.WriteField(field, value))
	}
	part, err := form.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="file"; filename="` + name + `"`}, "Content-Type": {contentType},
	})
	check(c.t, err)
	_, err = part.Write([]byte(content))
	check(c.t, err)
	check(c.t, form.Close())

	return c.do(http.MethodPost, "/admin/media", &body, map[string]string{
		"Content-Type": form.FormDataContentType(), "X-Requested-With": "XMLHttpRequest", "X-XSRF-TOKEN": c.cookie("XSRF-TOKEN"),
	})
}

type uploaded struct {
	Media struct {
		media.File
		URL string `json:"url"`
	} `json:"media"`
}

func storedFiles(t *testing.T) []string {
	t.Helper()
	files := []string{}
	err := filepath.WalkDir(mediaRoot, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, path)
		}
		return err
	})
	if !os.IsNotExist(err) {
		check(t, err)
	}

	return files
}

func TestUploadingMedia(t *testing.T) {
	fresh(t)
	check(t, os.RemoveAll(mediaRoot))
	staff := newUser(t, "administrator")
	c := signedIn(t, staff)

	var result uploaded
	var photo bytes.Buffer
	check(t, jpeg.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 700, 350)), nil))
	c.upload("Holiday photo.JPG", "image/png", photo.String(), map[string]string{"collection": "banners/2026", "alt": "Beach"}).
		json(t, http.StatusCreated, &result)
	file := result.Media
	equal(t, "name", file.FileName, "Holiday photo.JPG")
	equal(t, "type", file.MimeType+" "+file.Extension, "image/jpeg jpg")
	equal(t, "size", *file.Width == 700 && *file.Height == 350, true)
	equal(t, "uploader", *file.UploadedBy, staff.ID)
	equal(t, "folder", strings.HasPrefix(file.Path, "banners/2026/"), true)

	// The sizes are for the picture tag; nothing is made larger than the original.
	var sizes map[string]string
	check(t, json.Unmarshal(file.Srcset, &sizes))
	equal(t, "sizes", len(sizes), 6)
	visitor := newClient(t)
	for _, key := range []string{"original", "webp", "320", "320_webp", "640", "640_webp"} {
		served := visitor.do(http.MethodGet, strings.TrimPrefix(sizes[key], appURL), nil, nil)
		served.hasStatus(t, http.StatusOK)
		want := "image/jpeg"
		if strings.HasSuffix(key, "webp") {
			want = "image/webp"
		}
		equal(t, "type of "+key, served.Header.Get("Content-Type"), want)
		equal(t, "nosniff of "+key, served.Header.Get("X-Content-Type-Options"), "nosniff")
		equal(t, "type of "+key+" by its content", http.DetectContentType([]byte(served.body)), want)
	}

	var list struct {
		Data []struct {
			FileName string `json:"file_name"`
		}
	}
	c.get("/admin/media?collection=banners/2026&search=photo").prop(t, "media", &list)
	equal(t, "media list", len(list.Data), 1)
	c.get("/admin/media?collection=other").prop(t, "media", &list)
	equal(t, "media of another collection", len(list.Data), 0)

	c.send("DELETE", "/admin/media/"+file.Ulid, nil).redirectsTo(t, "/admin/media")
	visitor.do(http.MethodGet, strings.TrimPrefix(file.URL, appURL), nil, nil).hasStatus(t, http.StatusNotFound)
	equal(t, "rows kept for the products", count(t, "media", "deleted_at IS NOT NULL"), 1)
	equal(t, "log", count(t, "activity_logs", "module = 'media'"), 2)
}

func TestUploadsAreKnownByTheirContent(t *testing.T) {
	fresh(t)
	check(t, os.RemoveAll(mediaRoot))
	c := signedIn(t, newUser(t, "administrator"))

	for name, content := range map[string]string{
		"evil.html": evilPage, "evil.gif": evilPage, "evil.jpg": "<?php echo 1;", "evil.svg": evilPage, "evil.pdf": "MZ\x90\x00", "empty.png": "",
	} {
		result := c.upload(name, "image/gif", content, nil)
		var refusal struct{ Errors map[string][]string }
		result.json(t, http.StatusUnprocessableEntity, &refusal)
		if len(refusal.Errors["file"]) != 1 {
			t.Errorf("%s was refused with %v", name, refusal.Errors)
		}
	}
	equal(t, "files", len(storedFiles(t)), 0)

	// A page behind the first bytes of a picture gets the ending of a picture.
	for _, name := range []string{"evil.html", "evil.php", "evil.gif.html", "../../evil.html", "evil"} {
		var result uploaded
		c.upload(name, "text/html", "GIF89a\x01\x00\x01\x00\x00\x00\x00;"+evilPage, nil).json(t, http.StatusCreated, &result)
		equal(t, "ending of "+name, filepath.Ext(result.Media.Path), ".gif")
		served := newClient(t).do(http.MethodGet, "/storage/"+result.Media.Path, nil, nil)
		equal(t, "type of "+name, served.Header.Get("Content-Type"), "image/gif")
		equal(t, "nosniff of "+name, served.Header.Get("X-Content-Type-Options"), "nosniff")
	}
	for _, file := range storedFiles(t) {
		if filepath.Ext(file) != ".gif" {
			t.Errorf("%s was written", file)
		}
	}
}

func TestUploadedDrawingsCannotRunScripts(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "administrator"))
	var result uploaded
	c.upload("logo.svg", "image/svg+xml", `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)">`+
		`<script>alert(2)</script><a href="javascript:alert(3)"><path d="M0 0h1"/></a></svg>`, nil).json(t, http.StatusCreated, &result)

	equal(t, "sizes of a drawing", string(result.Media.Srcset), "null")

	served := newClient(t).do(http.MethodGet, "/storage/"+result.Media.Path, nil, nil)
	served.hasStatus(t, http.StatusOK)
	equal(t, "type", served.Header.Get("Content-Type"), "image/svg+xml")
	if strings.Contains(served.body, "alert") || !strings.Contains(served.body, `<path d="M0 0h1">`) {
		t.Errorf("the drawing is served as %s", served.body)
	}

	// Files from before the checks can still be in the folder.
	check(t, os.WriteFile(filepath.Join(mediaRoot, "old.html"), []byte(evilPage), 0o600))
	for _, path := range []string{"/storage/" + result.Media.Path, "/storage/old.html"} {
		policy := newClient(t).do(http.MethodGet, path, nil, nil).Header.Get("Content-Security-Policy")
		if !strings.Contains(policy, "default-src 'none'") || !strings.Contains(policy, "sandbox") || strings.Contains(policy, "allow-scripts") {
			t.Errorf("policy of %s = %q", path, policy)
		}
	}
}

func TestUploadsStayInTheirFolder(t *testing.T) {
	fresh(t)
	check(t, os.RemoveAll(mediaRoot))
	c := signedIn(t, newUser(t, "administrator"))
	picture := pngPicture(t, 1, 1)

	for _, collection := range []string{
		"../outside", "..", "a/../../outside", "/etc", "a//b", `..\outside`, "a/..", "./a", "a\x00b", "a/", strings.Repeat("a", 101),
	} {
		var refusal struct{ Errors map[string][]string }
		c.upload("a.png", "image/png", picture, map[string]string{"collection": collection}).json(t, http.StatusUnprocessableEntity, &refusal)
		if len(refusal.Errors["collection"]) != 1 {
			t.Errorf("collection %q was refused with %v", collection, refusal.Errors)
		}
	}
	equal(t, "files", len(storedFiles(t)), 0)

	// The path of a row can come from an older version or an import.
	outside := filepath.Join(filepath.Dir(mediaRoot), "outside.png")
	check(t, os.WriteFile(outside, []byte(picture), 0o600))
	file := newMedia(t)
	change(t, "media", file.ID, map[string]any{"path": "../outside.png"})
	c.send("DELETE", "/admin/media/"+file.Ulid, nil).redirectsTo(t, "/admin/media")
	if _, err := os.Stat(outside); err != nil {
		t.Errorf("a file outside the folder was removed: %v", err)
	}
	for _, path := range []string{"/storage/../outside.png", "/storage/%2e%2e/outside.png", "/storage/..%2foutside.png", "/storage/", "/storage/default"} {
		if status := newClient(t).do(http.MethodGet, path, nil, nil).StatusCode; status == http.StatusOK {
			t.Errorf("%s was served", path)
		}
	}
	for _, method := range []string{http.MethodPut, http.MethodPost, http.MethodDelete} {
		if status := c.send(method, "/storage/new.html", evilPage).StatusCode; status < 400 {
			t.Errorf("%s /storage/new.html gave %d", method, status)
		}
	}
}

func TestLargeUploadsAreRefused(t *testing.T) {
	fresh(t)
	check(t, os.RemoveAll(mediaRoot))
	c := signedIn(t, newUser(t, "administrator"))
	picture := pngPicture(t, 1, 1)

	var refusal struct{ Errors map[string][]string }
	c.upload("large.png", "image/png", picture+strings.Repeat("x", 20480*1024), nil).json(t, http.StatusUnprocessableEntity, &refusal)
	equal(t, "message", refusal.Errors["file"][0], "The file field must not be greater than 20480 kilobytes.")
	c.fetch(http.MethodPost, "/admin/media", map[string]any{"file": "text"}).json(t, http.StatusUnprocessableEntity, &refusal)
	equal(t, "message without a file", refusal.Errors["file"][0], "The file field is required.")
	equal(t, "files", len(storedFiles(t)), 0)

	// A small file that says it is a very large picture is kept without smaller copies.
	bomb := []byte(picture)
	copy(bomb[16:24], []byte{0, 0, 0xff, 0xff, 0, 0, 0xff, 0xff})
	binary.BigEndian.PutUint32(bomb[29:33], crc32.ChecksumIEEE(bomb[12:29]))
	var result uploaded
	c.upload("bomb.png", "image/png", string(bomb), nil).json(t, http.StatusCreated, &result)
	equal(t, "width it says", *result.Media.Width, 65535)
	equal(t, "sizes", string(result.Media.Srcset), "null")
	equal(t, "files", len(storedFiles(t)), 1)
}
