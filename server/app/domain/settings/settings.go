package settings

import (
	"visual-commerce/app/support"
)

type Setting struct {
	ID        uint64
	Group     string
	Key       string
	Value     support.JSON
	Type      string
	IsPublic  bool
	CreatedAt support.Time
	UpdatedAt support.Time
}

func (Setting) TableName() string { return "settings" }
