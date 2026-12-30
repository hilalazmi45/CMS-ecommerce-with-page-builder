package cms

import (
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/support"
)

// Resource is the page row, as the audit log keeps it.
type Resource struct {
	ID              uint64       `json:"id"`
	Ulid            string       `json:"ulid"`
	Title           string       `json:"title"`
	Slug            string       `json:"slug"`
	Status          string       `json:"status"`
	Template        string       `json:"template"`
	BuilderContent  support.JSON `json:"builder_content"`
	MetaTitle       *string      `json:"meta_title"`
	MetaDescription *string      `json:"meta_description"`
	OgImage         *string      `json:"og_image"`
	PublishedAt     support.Time `json:"published_at"`
	ScheduledAt     support.Time `json:"scheduled_at"`
	CreatedBy       *uint64      `json:"created_by"`
	CreatedAt       support.Time `json:"created_at"`
	UpdatedAt       support.Time `json:"updated_at"`
	DeletedAt       *string      `json:"deleted_at"`
}

// ListItem has the person in created_by instead of the number, as in Laravel.
type ListItem struct {
	Resource
	CreatedBy *identity.UserRow `json:"created_by"`
}

type FormResource struct {
	ListItem
	LatestRevision *PageRevision `json:"latest_revision"`
}

func newResource(p *Page) Resource {
	return Resource{
		ID: p.ID, Ulid: p.Ulid, Title: p.Title, Slug: p.Slug, Status: p.Status, Template: p.Template,
		BuilderContent: p.BuilderContent, MetaTitle: p.MetaTitle, MetaDescription: p.MetaDescription, OgImage: p.OgImage,
		PublishedAt: p.PublishedAt, ScheduledAt: p.ScheduledAt, CreatedBy: p.CreatedBy, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func NewListItem(p *Page) ListItem {
	item := ListItem{Resource: newResource(p)}
	if p.Creator != nil {
		creator := identity.NewUserRow(p.Creator)
		item.CreatedBy = &creator
	}

	return item
}
