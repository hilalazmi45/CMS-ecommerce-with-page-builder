package identity

import (
	"context"
	"slices"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
)

const (
	SuperAdministrator = "super_administrator"

	// noRoleLevel ranks a user without roles below every role.
	noRoleLevel = 99
)

// Actor is a user with the roles and permissions they hold right now.
type Actor struct {
	User        User
	Roles       []Role
	Permissions []string
}

func query(ctx context.Context) orm.Query { return facades.Orm().WithContext(ctx).Query() }

// FindUser returns nil when no live user matches.
func FindUser(ctx context.Context, column string, value any) (*User, error) {
	var users []User
	if err := query(ctx).Where(column, value).Limit(1).Get(&users); err != nil || len(users) == 0 {
		return nil, err
	}

	return &users[0], nil
}

func NewActor(ctx context.Context, user *User) (*Actor, error) {
	actor := &Actor{User: *user, Roles: []Role{}, Permissions: []string{}}

	err := query(ctx).Select("roles.*").
		Join("inner join role_user on role_user.role_id = roles.id").
		Where("role_user.user_id", user.ID).OrderBy("roles.id").Get(&actor.Roles)
	if err != nil || len(actor.Roles) == 0 {
		return actor, err
	}

	ids := make([]uint64, 0, len(actor.Roles))
	for _, role := range actor.Roles {
		ids = append(ids, role.ID)
	}
	err = query(ctx).Raw("SELECT DISTINCT permissions.code FROM permissions "+
		"INNER JOIN permission_role ON permission_role.permission_id = permissions.id "+
		"WHERE permission_role.role_id IN ? ORDER BY permissions.code", ids).Scan(&actor.Permissions)

	return actor, err
}

func (a *Actor) IsSuperAdmin() bool {
	return a != nil && slices.ContainsFunc(a.Roles, func(role Role) bool { return role.Slug == SuperAdministrator })
}

// IsStaff separates people who work in the admin from customers.
func (a *Actor) IsStaff() bool { return a.IsSuperAdmin() || (a != nil && len(a.Permissions) > 0) }

// Level is the rank of the highest role; 1 is the top.
func (a *Actor) Level() uint {
	level := uint(noRoleLevel)
	for _, role := range a.Roles {
		level = min(level, role.Level)
	}

	return level
}

func (a *Actor) holds(code string) bool { return slices.Contains(a.Permissions, code) }
