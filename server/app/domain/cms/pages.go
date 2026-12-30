package cms

import (
	"context"
	"errors"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/support"
)

func query(ctx context.Context) orm.Query { return facades.Orm().WithContext(ctx).Query() }

// Home is the published home page, or nil.
func Home(ctx context.Context) (*Page, error) {
	return first(query(ctx).Where("status", "published").Where("(slug = ? OR template = ?)", "home", "home").OrderBy("id"))
}

// Published is the published page with this slug, or nil.
func Published(ctx context.Context, slug string) (*Page, error) {
	return first(query(ctx).Where("status", "published").Where("slug", slug))
}

func first(q orm.Query) (*Page, error) {
	var page Page
	err := q.FirstOrFail(&page)
	if errors.Is(support.Found(err), support.ErrNotFound) {
		return nil, nil
	}

	return &page, err
}

const pageClass = `App\Domain\Cms\Models\CmsPage`

type Filter struct{ Status, Search string }

// Pages is the admin list, newest first.
func Pages(ctx context.Context, filter Filter) orm.Query {
	q := query(ctx).With("Creator").OrderByDesc("created_at").OrderByDesc("id")
	if filter.Status != "" {
		q = q.Where("status", filter.Status)
	}
	if filter.Search != "" {
		q = q.Where("title LIKE ?", "%"+filter.Search+"%")
	}

	return q
}

func Find(ctx context.Context, ulid string) (*Page, error) {
	var page Page
	err := query(ctx).With("Creator").Where("ulid", ulid).FirstOrFail(&page)

	return &page, support.Found(err)
}

// LatestRevision is nil for a page without revisions.
func LatestRevision(ctx context.Context, pageID uint64) (*PageRevision, error) {
	var revisions []PageRevision
	err := query(ctx).Where("page_id", pageID).OrderByDesc("created_at").OrderByDesc("id").Limit(1).Get(&revisions)
	if err != nil || len(revisions) == 0 {
		return nil, err
	}

	return &revisions[0], nil
}

// Save creates the page when it is new, with an empty first draft.
func Save(ctx context.Context, source activity.Source, page *Page, columns map[string]any) error {
	change := activity.Change{Module: "cms", Action: "page_created", EntityType: pageClass}
	if page.ID != 0 {
		change.Action, change.Old = "page_updated", newResource(page)
	}

	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if page.ID == 0 {
			page.Ulid, columns["created_by"] = support.NewULID(), source.UserID
		}
		if err := support.SaveRow(tx, "cms_pages", page.ID, page.Ulid, columns); err != nil {
			return err
		}
		if err := tx.Where("ulid", page.Ulid).FirstOrFail(page); err != nil {
			return err
		}
		if change.Old == nil {
			if _, err := addRevision(tx, source, page.ID, support.JSON(pagebuilder.Empty), "Initial draft"); err != nil {
				return err
			}
		}
		change.EntityID, change.New = page.ID, newResource(page)

		return activity.Log(tx, source, change)
	})
}

// SaveContent keeps a draft of the content, or publishes the page with it.
func SaveContent(ctx context.Context, source activity.Source, page *Page, content support.JSON, publish bool) error {
	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if !publish {
			if _, err := addRevision(tx, source, page.ID, content, "Auto-save"); err != nil {
				return err
			}

			return activity.Log(tx, source, activity.Change{
				Module: "cms", Action: "page_updated", EntityType: pageClass, EntityID: page.ID,
				Old: newResource(page), New: newResource(page),
			})
		}

		revisionID, err := addRevision(tx, source, page.ID, content, "Published")
		if err != nil {
			return err
		}
		if _, err := tx.Model(&Page{}).Where("id", page.ID).
			Update(map[string]any{"status": "published", "published_at": support.Now()}); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: "cms", Action: "page_published", EntityType: pageClass, EntityID: page.ID,
			New: map[string]any{"revision_id": revisionID},
		})
	})
}

func addRevision(tx orm.Query, source activity.Source, pageID uint64, content support.JSON, label string) (uint64, error) {
	revision := PageRevision{PageID: pageID, Content: content, Label: &label, CreatedBy: &source.UserID, CreatedAt: support.Now()}
	err := tx.Create(&revision)

	return revision.ID, err
}

func Delete(ctx context.Context, source activity.Source, page *Page) error {
	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if _, err := tx.Where("id", page.ID).Delete(&Page{}); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: "cms", Action: "page_deleted", EntityType: pageClass, EntityID: page.ID, Old: newResource(page),
		})
	})
}
