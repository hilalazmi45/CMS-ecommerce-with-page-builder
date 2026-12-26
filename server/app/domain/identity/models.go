package identity

import (
	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type User struct {
	ID                 uint64
	Ulid               string
	Name               string
	Email              string
	EmailVerifiedAt    support.Time
	Password           string `json:"-"`
	IsActive           bool
	MustChangePassword bool
	LastLoginAt        support.Time
	RememberToken      *string `json:"-"`
	CreatedAt          support.Time
	UpdatedAt          support.Time
	DeletedAt          gorm.DeletedAt

	Roles []Role `gorm:"many2many:role_user"`
}

func (User) TableName() string { return "users" }

// CanSignIn is false for whoever is deactivated or must first choose a new password.
func (u *User) CanSignIn() bool { return u.IsActive && !u.MustChangePassword }

type Role struct {
	ID           uint64
	Ulid         string
	Name         string
	Slug         string
	Description  *string
	Level        uint
	IsSystemRole bool
	IsCustomRole bool
	CreatedBy    *uint64
	CreatedAt    support.Time
	UpdatedAt    support.Time
	DeletedAt    gorm.DeletedAt

	Permissions []Permission `gorm:"many2many:permission_role"`
}

func (Role) TableName() string { return "roles" }

type Permission struct {
	ID          uint64
	Code        string
	Module      string
	Action      string
	Description *string
	CreatedAt   support.Time
	UpdatedAt   support.Time
}

func (Permission) TableName() string { return "permissions" }

type PasswordResetToken struct {
	Email     string
	Token     string
	CreatedAt support.Time
}

func (PasswordResetToken) TableName() string { return "password_reset_tokens" }
