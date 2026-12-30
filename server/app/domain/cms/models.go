package cms

import (
	"gorm.io/gorm"

	"visual-commerce/app/domain/identity"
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

	Creator *identity.User `gorm:"foreignKey:CreatedBy"`
}

func (Page) TableName() string { return "cms_pages" }

type PageRevision struct {
	ID        uint64       `json:"id"`
	PageID    uint64       `json:"page_id"`
	Content   support.JSON `json:"content"`
	Label     *string      `json:"label"`
	CreatedBy *uint64      `json:"created_by"`
	CreatedAt support.Time `json:"created_at"`
}

func (PageRevision) TableName() string { return "cms_page_revisions" }
