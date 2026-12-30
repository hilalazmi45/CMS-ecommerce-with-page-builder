package identity

import (
	"time"

	"gorm.io/gorm"

	"visual-commerce/app/support"
)

// RoleResource is the complete role row, as Laravel sends it to the admin pages.
type RoleResource struct {
	ID           uint64       `json:"id"`
	Ulid         string       `json:"ulid"`
	Name         string       `json:"name"`
	Slug         string       `json:"slug"`
	Description  *string      `json:"description"`
	Level        uint         `json:"level"`
	IsSystemRole bool         `json:"is_system_role"`
	IsCustomRole bool         `json:"is_custom_role"`
	CreatedBy    *uint64      `json:"created_by"`
	CreatedAt    support.Time `json:"created_at"`
	UpdatedAt    support.Time `json:"updated_at"`
	DeletedAt    *time.Time   `json:"deleted_at"`
}

type RoleListItem struct {
	RoleResource
	UsersCount       int64 `json:"users_count"`
	PermissionsCount int64 `json:"permissions_count"`
}

type RoleDetail struct {
	RoleResource
	Permissions []RolePermission `json:"permissions"`
}

type PermissionResource struct {
	ID          uint64       `json:"id"`
	Code        string       `json:"code"`
	Module      string       `json:"module"`
	Action      string       `json:"action"`
	Description *string      `json:"description"`
	CreatedAt   support.Time `json:"created_at"`
	UpdatedAt   support.Time `json:"updated_at"`
}

type RolePermission struct {
	PermissionResource
	Pivot struct {
		RoleID       uint64 `json:"role_id"`
		PermissionID uint64 `json:"permission_id"`
	} `json:"pivot"`
}

type RoleOption struct {
	ID    uint64 `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Level uint   `json:"level"`
}

// UserRow is the user row without the password hash and remember token.
type UserRow struct {
	ID                 uint64       `json:"id"`
	Ulid               string       `json:"ulid"`
	Name               string       `json:"name"`
	Email              string       `json:"email"`
	EmailVerifiedAt    support.Time `json:"email_verified_at"`
	IsActive           bool         `json:"is_active"`
	MustChangePassword bool         `json:"must_change_password"`
	LastLoginAt        support.Time `json:"last_login_at"`
	CreatedAt          support.Time `json:"created_at"`
	UpdatedAt          support.Time `json:"updated_at"`
	DeletedAt          *time.Time   `json:"deleted_at"`
}

type UserResource struct {
	UserRow
	Roles []UserRole `json:"roles"`
}

type UserRole struct {
	RoleResource
	Pivot struct {
		UserID uint64 `json:"user_id"`
		RoleID uint64 `json:"role_id"`
	} `json:"pivot"`
}

func NewUserRow(user *User) UserRow {
	return UserRow{
		ID: user.ID, Ulid: user.Ulid, Name: user.Name, Email: user.Email, EmailVerifiedAt: user.EmailVerifiedAt,
		IsActive: user.IsActive, MustChangePassword: user.MustChangePassword, LastLoginAt: user.LastLoginAt,
		CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt, DeletedAt: deletedAt(user.DeletedAt),
	}
}

func NewUserResource(user *User) UserResource {
	resource := UserResource{UserRow: NewUserRow(user), Roles: make([]UserRole, 0, len(user.Roles))}
	for i := range user.Roles {
		role := UserRole{RoleResource: NewRoleResource(&user.Roles[i])}
		role.Pivot.UserID, role.Pivot.RoleID = user.ID, role.ID
		resource.Roles = append(resource.Roles, role)
	}

	return resource
}

func NewRoleResource(role *Role) RoleResource {
	return RoleResource{
		ID: role.ID, Ulid: role.Ulid, Name: role.Name, Slug: role.Slug, Description: role.Description,
		Level: role.Level, IsSystemRole: role.IsSystemRole, IsCustomRole: role.IsCustomRole,
		CreatedBy: role.CreatedBy, CreatedAt: role.CreatedAt, UpdatedAt: role.UpdatedAt, DeletedAt: deletedAt(role.DeletedAt),
	}
}

func NewRoleDetail(role *Role) RoleDetail {
	detail := RoleDetail{RoleResource: NewRoleResource(role), Permissions: make([]RolePermission, 0, len(role.Permissions))}
	for i := range role.Permissions {
		permission := RolePermission{PermissionResource: NewPermissionResource(&role.Permissions[i])}
		permission.Pivot.RoleID, permission.Pivot.PermissionID = role.ID, permission.ID
		detail.Permissions = append(detail.Permissions, permission)
	}

	return detail
}

func NewPermissionResource(p *Permission) PermissionResource {
	return PermissionResource{
		ID: p.ID, Code: p.Code, Module: p.Module, Action: p.Action, Description: p.Description,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func deletedAt(at gorm.DeletedAt) *time.Time {
	if !at.Valid {
		return nil
	}

	return &at.Time
}

// AuthResource tells every page who is signed in and what they may do.
type AuthResource struct {
	User         *AuthUser `json:"user"`
	Roles        []string  `json:"roles"`
	Permissions  []string  `json:"permissions"`
	IsSuperAdmin bool      `json:"isSuperAdmin"`
}

type AuthUser struct {
	ID    uint64 `json:"id"`
	Ulid  string `json:"ulid"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewAuthResource(actor *Actor) AuthResource {
	resource := AuthResource{Roles: []string{}, Permissions: []string{}}
	if actor == nil {
		return resource
	}

	user := actor.User
	resource.User = &AuthUser{ID: user.ID, Ulid: user.Ulid, Name: user.Name, Email: user.Email}
	for _, role := range actor.Roles {
		resource.Roles = append(resource.Roles, role.Slug)
	}
	resource.Permissions, resource.IsSuperAdmin = actor.Permissions, actor.IsSuperAdmin()

	return resource
}
