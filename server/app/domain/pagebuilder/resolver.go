package pagebuilder

import (
	"context"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/support"
)

type Condition struct {
	Mode string `json:"mode"`
	Rule string `json:"rule"`
}

type Template struct {
	ID         uint64
	Type       string
	Content    support.JSON
	Conditions support.JSON
}

// MatchedContent returns the content of the most specific active template of
// one type, or nil. Ties go to the most recently updated.
func MatchedContent(ctx context.Context, templateType string, page Context) (support.JSON, error) {
	var templates []Template
	err := facades.Orm().WithContext(ctx).Query().Table("page_builder_theme_templates").
		Select("id", "type", "content", "conditions").
		Where("is_active", true).Where("type", templateType).WhereNull("deleted_at").
		OrderByDesc("updated_at").OrderByDesc("id").
		Get(&templates)
	if err != nil {
		return nil, err
	}

	return pick(templates, page)
}

func pick(templates []Template, page Context) (support.JSON, error) {
	var best support.JSON
	bestScore := -1

	for _, template := range templates {
		var conditions []Condition
		if err := template.Conditions.Decode(&conditions); err != nil {
			return nil, err
		}

		if score, ok := evaluate(conditions, page); ok && score > bestScore {
			best, bestScore = template.Content, score
		}
	}

	return best, nil
}

func evaluate(conditions []Condition, page Context) (int, bool) {
	if len(conditions) == 0 {
		return specificity("entire_site"), true
	}

	score := -1
	for _, condition := range conditions {
		if !page.Matches(condition.Rule) {
			continue
		}
		if condition.Mode == "exclude" {
			return 0, false
		}
		score = max(score, specificity(condition.Rule))
	}

	return score, score >= 0
}
