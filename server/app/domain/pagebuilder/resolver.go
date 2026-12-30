package pagebuilder

import (
	"context"
	"encoding/json"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/support"
)

// Empty is the content of a page that nobody has built yet.
const Empty = `{"schemaVersion":1,"components":[]}`

type Condition struct {
	Mode string `json:"mode" form:"mode"`
	Rule string `json:"rule" form:"rule"`
}

// MatchedContent returns the content of the most specific active template of
// one type, or nil. Ties go to the most recently updated.
func MatchedContent(ctx context.Context, templateType string, page Context) (support.JSON, error) {
	var templates []Template
	err := facades.Orm().WithContext(ctx).Query().
		Select("id", "type", "content", "conditions").
		Where("is_active", true).Where("type", templateType).
		OrderByDesc("updated_at").OrderByDesc("id").
		Get(&templates)
	if err != nil {
		return nil, err
	}

	content, err := pick(templates, page)
	if err != nil {
		return nil, err
	}

	return Clean(content)
}

// OwnOrArchive is the content of a brand or category: its own, or that of the
// matching archive template.
func OwnOrArchive(ctx context.Context, own support.JSON, page Context) (support.JSON, error) {
	var document struct {
		Components []json.RawMessage `json:"components"`
	}
	if err := own.Decode(&document); err != nil {
		return nil, err
	}
	if len(document.Components) == 0 {
		if matched, err := MatchedContent(ctx, "archive", page); err != nil || matched != nil {
			return matched, err
		}
	}

	return Own(own)
}

// Own is the document's stored content, or an empty page.
func Own(content support.JSON) (support.JSON, error) {
	if len(content) == 0 || string(content) == "null" {
		return support.JSON(Empty), nil
	}

	return Clean(content)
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
