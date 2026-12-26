package pagebuilder

import (
	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type Template struct {
	ID         uint64
	Ulid       string
	Name       string
	Type       string
	Content    support.JSON
	Conditions support.JSON
	IsActive   bool
	CreatedBy  *uint64
	CreatedAt  support.Time
	UpdatedAt  support.Time
	DeletedAt  gorm.DeletedAt
}

func (Template) TableName() string { return "page_builder_theme_templates" }

type SavedTemplate struct {
	ID             uint64
	Ulid           string
	Name           string
	Type           string
	Content        support.JSON
	PreviewImageID *uint64
	IsGlobal       bool
	CreatedBy      *uint64
	CreatedAt      support.Time
	UpdatedAt      support.Time
	DeletedAt      gorm.DeletedAt
}

func (SavedTemplate) TableName() string { return "page_builder_templates" }

type Revision struct {
	ID          uint64
	OwnerType   string
	OwnerID     uint64
	Content     support.JSON
	Label       *string
	IsPublished bool
	CreatedBy   *uint64
	CreatedAt   support.Time
}

func (Revision) TableName() string { return "builder_revisions" }
