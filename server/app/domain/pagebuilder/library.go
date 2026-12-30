package pagebuilder

import (
	"context"
	"encoding/json"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/support"
)

type SavedTemplateResource struct {
	Ulid           string       `json:"ulid"`
	Name           string       `json:"name"`
	Type           string       `json:"type"`
	IsGlobal       bool         `json:"is_global"`
	CreatedAt      *string      `json:"created_at"`
	ComponentCount int          `json:"component_count"`
	Content        support.JSON `json:"content"`
}

// SavedTemplates lists the user's own templates and the shared ones.
func SavedTemplates(ctx context.Context, userID uint64) ([]SavedTemplateResource, error) {
	var templates []SavedTemplate
	err := facades.Orm().WithContext(ctx).Query().Where("(is_global = ? OR created_by = ?)", true, userID).
		OrderByDesc("created_at").OrderByDesc("id").Get(&templates)
	if err != nil {
		return nil, err
	}

	resources := make([]SavedTemplateResource, 0, len(templates))
	for _, template := range templates {
		content, err := Clean(template.Content)
		if err != nil {
			return nil, err
		}
		count, err := countComponents(content)
		if err != nil {
			return nil, err
		}
		resource := SavedTemplateResource{
			Ulid: template.Ulid, Name: template.Name, Type: template.Type, IsGlobal: template.IsGlobal,
			ComponentCount: count, Content: content,
		}
		if template.CreatedAt.Valid {
			created := template.CreatedAt.Format("2006-01-02T15:04:05-07:00")
			resource.CreatedAt = &created
		}
		resources = append(resources, resource)
	}

	return resources, nil
}

// SaveTemplate keeps content, which must come from Clean, for later use.
func SaveTemplate(ctx context.Context, template *SavedTemplate) error {
	template.Ulid = support.NewULID()
	template.CreatedAt = support.Now()
	template.UpdatedAt = template.CreatedAt

	return facades.Orm().WithContext(ctx).Query().Create(template)
}

func FindSavedTemplate(ctx context.Context, ulid string) (*SavedTemplate, error) {
	var template SavedTemplate
	err := facades.Orm().WithContext(ctx).Query().Where("ulid", ulid).FirstOrFail(&template)

	return &template, support.Found(err)
}

func DeleteSavedTemplate(ctx context.Context, template *SavedTemplate) error {
	_, err := facades.Orm().WithContext(ctx).Query().Where("id", template.ID).Delete(&SavedTemplate{})
	return err
}

// ThemeTemplates lists the headers, footers and layouts of the shop.
func ThemeTemplates(ctx context.Context) ([]Template, error) {
	var templates []Template
	err := facades.Orm().WithContext(ctx).Query().Select("id", "ulid", "name", "type", "is_active", "conditions").
		OrderBy("type").OrderBy("name").OrderBy("id").Get(&templates)

	return templates, err
}

func FindThemeTemplate(ctx context.Context, ulid string) (*Template, error) {
	var template Template
	err := facades.Orm().WithContext(ctx).Query().Where("ulid", ulid).FirstOrFail(&template)

	return &template, support.Found(err)
}

func SaveConditions(ctx context.Context, template *Template, conditions []Condition) error {
	encoded, err := json.Marshal(conditions)
	if err != nil {
		return err
	}
	_, err = facades.Orm().WithContext(ctx).Query().Model(&Template{}).Where("id", template.ID).
		Update(map[string]any{"conditions": support.JSON(encoded)})

	return err
}
