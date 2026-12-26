package cms

import (
	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type Page struct {
	ID              uint64
	Ulid            string
	Title           string
	Slug            string
	Status          string
	Template        string
	BuilderContent  support.JSON
	MetaTitle       *string
	MetaDescription *string
	OgImage         *string
	PublishedAt     support.Time
	ScheduledAt     support.Time
	CreatedBy       *uint64
	CreatedAt       support.Time
	UpdatedAt       support.Time
	DeletedAt       gorm.DeletedAt
}

func (Page) TableName() string { return "cms_pages" }

type PageRevision struct {
	ID        uint64
	PageID    uint64
	Content   support.JSON
	Label     *string
	CreatedBy *uint64
	CreatedAt support.Time
}

func (PageRevision) TableName() string { return "cms_page_revisions" }
