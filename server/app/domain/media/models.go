// Package media keeps the files that staff upload for the shop.
package media

import (
	"strings"

	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type File struct {
	ID         uint64         `json:"id"`
	Ulid       string         `json:"ulid"`
	Disk       string         `json:"disk"`
	Path       string         `json:"path"`
	FileName   string         `json:"file_name"`
	MimeType   string         `json:"mime_type"`
	Extension  string         `json:"extension"`
	Size       uint64         `json:"size"`
	Width      *uint          `json:"width"`
	Height     *uint          `json:"height"`
	Srcset     support.JSON   `json:"srcset"`
	Alt        *string        `json:"alt"`
	Title      *string        `json:"title"`
	Collection *string        `json:"collection"`
	UploadedBy *uint64        `json:"uploaded_by"`
	CreatedAt  support.Time   `json:"created_at"`
	UpdatedAt  support.Time   `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at"`
}

func (File) TableName() string { return "media" }

// URL returns remote paths unchanged and maps local ones to the public disk.
func (f *File) URL(appURL string) string {
	if strings.HasPrefix(f.Path, "http://") || strings.HasPrefix(f.Path, "https://") {
		return f.Path
	}

	return strings.TrimRight(appURL, "/") + "/storage/" + strings.TrimLeft(f.Path, "/")
}
