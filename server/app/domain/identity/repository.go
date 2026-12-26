package identity

import (
	"context"

	"github.com/goravel/framework/contracts/database/orm"
)

func FindRole(ctx context.Context, ulid string) (*Role, error) {
	var roles []Role
	err := query(ctx).With("Permissions", func(q orm.Query) orm.Query { return q.OrderBy("permissions.id") }).
		Where("ulid", ulid).Limit(1).Get(&roles)
	if err != nil || len(roles) == 0 {
		return nil, err
	}

	return &roles[0], nil
}

func RolesWithCounts(ctx context.Context) ([]RoleListItem, error) {
	var roles []Role
	if err := query(ctx).OrderBy("level").OrderBy("id").Get(&roles); err != nil {
		return nil, err
	}

	users, err := countByRole(ctx, "SELECT role_id, COUNT(*) AS total FROM role_user "+
		"INNER JOIN users ON users.id = role_user.user_id AND users.deleted_at IS NULL GROUP BY role_id")
	if err != nil {
		return nil, err
	}
	permissions, err := countByRole(ctx, "SELECT role_id, COUNT(*) AS total FROM permission_role GROUP BY role_id")
	if err != nil {
		return nil, err
	}

	items := make([]RoleListItem, 0, len(roles))
	for i := range roles {
		id := roles[i].ID
		items = append(items, RoleListItem{NewRoleResource(&roles[i]), users[id], permissions[id]})
	}

	return items, nil
}

func countByRole(ctx context.Context, sql string) (map[uint64]int64, error) {
	var rows []struct {
		RoleID uint64
		Total  int64
	}
	err := query(ctx).Raw(sql).Scan(&rows)

	counts := make(map[uint64]int64, len(rows))
	for _, row := range rows {
		counts[row.RoleID] = row.Total
	}

	return counts, err
}

func RoleOptions(ctx context.Context) ([]RoleOption, error) {
	options := []RoleOption{}

	err := query(ctx).Model(&Role{}).Select("id", "name", "slug", "level").
		OrderBy("level").OrderBy("id").Scan(&options)

	return options, err
}

func AllPermissions(ctx context.Context) ([]PermissionResource, error) {
	var permissions []Permission
	err := query(ctx).OrderBy("module").OrderBy("action").Get(&permissions)

	resources := make([]PermissionResource, 0, len(permissions))
	for i := range permissions {
		resources = append(resources, NewPermissionResource(&permissions[i]))
	}

	return resources, err
}

// UsersByName is the query behind the user list.
func UsersByName(ctx context.Context) orm.Query {
	return query(ctx).With("Roles", func(q orm.Query) orm.Query { return q.OrderBy("roles.id") }).
		OrderBy("name").OrderBy("id")
}
