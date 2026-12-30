package pagebuilder

import (
	"context"
	"fmt"
	"strings"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/support"
)

const (
	autoSaveLabel  = "Auto-save"
	keptAutoSaves  = 20
	listedVersions = 50
)

// kind is where one type of document lives. The class is the PHP name that the
// revisions and the audit log already hold.
type kind struct {
	table, class, column, title string
	softDeletes, publishes      bool
}

var theme = kind{
	table: "page_builder_theme_templates", class: `App\Domain\PageBuilder\Models\ThemeTemplate`,
	column: "content", title: "name", softDeletes: true,
}

var kinds = map[string]kind{
	"page": {
		table: "cms_pages", class: `App\Domain\Cms\Models\CmsPage`,
		column: "builder_content", title: "title", softDeletes: true, publishes: true,
	},
	"category": {
		table: "product_categories", class: `App\Domain\Catalogue\Models\ProductCategory`, column: "builder_content", title: "name",
	},
	"brand": {
		table: "product_brands", class: `App\Domain\Catalogue\Models\ProductBrand`, column: "builder_content", title: "name",
	},
	"header": theme, "footer": theme, "product": theme, "theme": theme,
}

// Document is anything the page builder can edit.
type Document struct {
	Type, Ulid, Title string
	Content           support.JSON

	id   uint64
	kind kind
}

func (d *Document) IsTheme() bool { return d.kind == theme }

// FindDocument gives support.ErrNotFound for an unknown type too.
func FindDocument(ctx context.Context, documentType, ulid string) (*Document, error) {
	kind, known := kinds[documentType]
	if !known {
		return nil, support.ErrNotFound
	}

	columns := []string{"id", "ulid", kind.title + " AS title", kind.column + " AS content"}
	if kind == theme {
		columns = append(columns, "type")
	}
	q := facades.Orm().WithContext(ctx).Query().Table(kind.table).Select(columns...).Where("ulid", ulid)
	if kind.softDeletes {
		q = q.WhereNull("deleted_at")
	}
	var rows []struct {
		ID                uint64
		Ulid, Title, Type string
		Content           support.JSON
	}
	if err := q.Limit(1).Get(&rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, support.ErrNotFound
	}

	row := rows[0]
	document := &Document{Type: documentType, Ulid: row.Ulid, Title: row.Title, Content: row.Content, id: row.ID, kind: kind}
	if kind == theme && row.Type != "" {
		document.Title = strings.ToUpper(row.Type[:1]) + row.Type[1:] + " — " + row.Title
	}

	return document, nil
}

// SaveDocument puts the content on the site and keeps it as a revision. The
// content must come from Clean.
func SaveDocument(
	ctx context.Context, source activity.Source, document *Document, content support.JSON, label *string, publish bool,
) (*Revision, error) {
	revision := &Revision{
		OwnerType: document.kind.class, OwnerID: document.id, Content: content, Label: label, IsPublished: publish,
		CreatedBy: &source.UserID, CreatedAt: support.Now(),
	}
	if label == nil {
		standard := autoSaveLabel
		if publish {
			standard = "Published"
		}
		revision.Label = &standard
	}
	values := map[string]any{document.kind.column: content}
	if publish && document.kind.publishes {
		values["status"], values["published_at"] = "published", support.Now()
	}
	action := "saved"
	if publish {
		action = "published"
	}

	return revision, facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if err := support.SaveRow(tx, document.kind.table, document.id, document.Ulid, values); err != nil {
			return err
		}
		if err := tx.Create(revision); err != nil {
			return err
		}
		if err := pruneAutoSaves(tx, document); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: "page_builder", Action: action, EntityType: document.kind.class, EntityID: document.id,
			New: map[string]any{"revision_id": revision.ID, "label": revision.Label},
		})
	})
}

// pruneAutoSaves keeps the newest automatic saves and every named revision.
func pruneAutoSaves(tx orm.Query, document *Document) error {
	var ids []uint64
	err := tx.Model(&Revision{}).Where("owner_type", document.kind.class).Where("owner_id", document.id).
		Where("label", autoSaveLabel).OrderByDesc("created_at").OrderByDesc("id").
		Offset(keptAutoSaves).Limit(100).Pluck("id", &ids)
	if err != nil || len(ids) == 0 {
		return err
	}
	_, err = tx.WhereIn("id", support.Anys(ids)).Delete(&Revision{})

	return err
}

type RevisionResource struct {
	ID             uint64       `json:"id"`
	Label          *string      `json:"label"`
	IsPublished    bool         `json:"is_published"`
	Author         *string      `json:"author"`
	CreatedAt      support.Time `json:"created_at"`
	ComponentCount int          `json:"component_count"`
}

func (d *Document) Revisions(ctx context.Context) ([]RevisionResource, error) {
	var rows []struct {
		Revision
		Author *string
	}
	err := facades.Orm().WithContext(ctx).Query().Table("builder_revisions").
		Select("builder_revisions.*", "users.name AS author").
		Join("LEFT JOIN users ON users.id = builder_revisions.created_by AND users.deleted_at IS NULL").
		Where("owner_type", d.kind.class).Where("owner_id", d.id).
		OrderByDesc("builder_revisions.created_at").OrderByDesc("builder_revisions.id").Limit(listedVersions).Get(&rows)
	if err != nil {
		return nil, err
	}

	resources := make([]RevisionResource, 0, len(rows))
	for _, row := range rows {
		count, err := countComponents(row.Content)
		if err != nil {
			return nil, err
		}
		resources = append(resources, RevisionResource{
			ID: row.ID, Label: row.Label, IsPublished: row.IsPublished, Author: row.Author, CreatedAt: row.CreatedAt, ComponentCount: count,
		})
	}

	return resources, nil
}

// Restore saves an earlier revision of the document again.
func Restore(ctx context.Context, source activity.Source, document *Document, revisionID uint64) (*Revision, error) {
	var revision Revision
	err := facades.Orm().WithContext(ctx).Query().
		Where("owner_type", document.kind.class).Where("owner_id", document.id).Where("id", revisionID).FirstOrFail(&revision)
	if err != nil {
		return nil, support.Found(err)
	}
	content, err := Own(revision.Content)
	if err != nil {
		return nil, err
	}
	label := fmt.Sprintf("Restored from #%d", revision.ID)

	return SaveDocument(ctx, source, document, content, &label, false)
}

// countComponents counts the top level only, as the list of revisions shows it.
func countComponents(content support.JSON) (int, error) {
	var document struct{ Components any }
	if err := content.Decode(&document); err != nil {
		return 0, err
	}
	components, _ := items(document.Components)

	return len(components), nil
}
