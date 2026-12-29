package identity

import (
	"context"
	"slices"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/support"
)

const (
	userClass = `App\Models\User`
	roleClass = `App\Models\Role`
)

// FieldError is a refusal to show next to one form field.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string             { return e.Message }
func (e *FieldError) Fields() map[string]string { return map[string]string{e.Field: e.Message} }

type RoleInput struct {
	Name, Slug    string
	Description   *string
	Level         uint
	PermissionIDs []uint64
	// KeepPermissions is set when the form did not send any permission list.
	KeepPermissions bool
}

// SaveRole creates the role when it is new. An actor cannot put a role above
// themselves or give it a permission they do not hold.
func SaveRole(ctx context.Context, actor *Actor, source activity.Source, role *Role, input RoleInput) error {
	if role.Slug == SuperAdministrator && input.Slug != role.Slug {
		return &FieldError{"slug", "The slug of this role cannot change."}
	}
	if !actor.IsSuperAdmin() {
		if input.Level < actor.Level() {
			return &FieldError{"level", "You cannot set a level above your own."}
		}
		if input.Slug == SuperAdministrator {
			return &FieldError{"slug", "This slug is reserved."}
		}
		if err := checkPermissions(ctx, actor, role.ID, input); err != nil {
			return err
		}
	}

	change := activity.Change{Module: "role", Action: "created", EntityType: roleClass}
	if role.ID != 0 {
		change.Action = "updated"
		change.Old = map[string]any{"name": role.Name, "slug": role.Slug}
	}
	change.New = map[string]any{"name": input.Name, "slug": input.Slug}

	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if role.ID == 0 {
			*role = Role{
				Ulid: support.NewULID(), Name: input.Name, Slug: input.Slug, Description: input.Description,
				Level: input.Level, IsCustomRole: true, CreatedBy: &actor.User.ID,
			}
			if err := tx.Omit("Permissions").Create(role); err != nil {
				return err
			}
		} else if _, err := tx.Model(&Role{}).Where("id", role.ID).Update(map[string]any{
			"name": input.Name, "slug": input.Slug, "description": input.Description, "level": input.Level,
		}); err != nil {
			return err
		}

		if !input.KeepPermissions {
			if err := SyncPermissions(tx, role.ID, input.PermissionIDs); err != nil {
				return err
			}
		}
		change.EntityID = role.ID

		return activity.Log(tx, source, change)
	})
}

// checkPermissions lets a role keep what it already has.
func checkPermissions(ctx context.Context, actor *Actor, roleID uint64, input RoleInput) error {
	added := input.PermissionIDs
	if roleID != 0 {
		var current []uint64
		err := query(ctx).Table("permission_role").Where("role_id", roleID).Pluck("permission_id", &current)
		if err != nil {
			return err
		}
		added = without(added, current)
	}
	if len(added) == 0 {
		return nil
	}

	var permissions []Permission
	if err := query(ctx).WhereIn("id", support.Anys(added)).Get(&permissions); err != nil {
		return err
	}
	if !actor.holdsAll(permissions) {
		return &FieldError{"permission_ids", "You cannot give a permission you do not have."}
	}

	return nil
}

func DeleteRole(ctx context.Context, source activity.Source, role *Role) error {
	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		for _, table := range []string{"permission_role", "role_user"} {
			if _, err := tx.Exec("DELETE FROM "+table+" WHERE role_id = ?", role.ID); err != nil {
				return err
			}
		}
		if _, err := tx.Where("id", role.ID).Delete(&Role{}); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: "role", Action: "deleted", EntityType: roleClass, EntityID: role.ID,
			Old: map[string]any{"name": role.Name},
		})
	})
}

type UserInput struct {
	Name, Email string
	// Password is empty to keep the current one.
	Password string
	// IsActive is nil when the form did not send it.
	IsActive *bool
	RoleIDs  []uint64
	// KeepRoles is set when the form did not send any role list.
	KeepRoles bool
}

// CreateStaff adds an account whose password must be replaced at first sign-in.
func CreateStaff(ctx context.Context, actor *Actor, source activity.Source, input UserInput) error {
	if err := checkRoles(ctx, actor, input.RoleIDs); err != nil {
		return err
	}

	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		user, err := CreateUser(tx, NewUser{
			Name: input.Name, Email: input.Email, Password: input.Password,
			IsActive: input.IsActive == nil || *input.IsActive, MustChangePassword: true,
		})
		if err != nil {
			return err
		}
		if err := SyncRoles(tx, user.ID, input.RoleIDs); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: "user", Action: "created", EntityType: userClass, EntityID: user.ID,
			New: map[string]any{"name": user.Name, "email": user.Email},
		})
	})
}

func UpdateUser(ctx context.Context, actor *Actor, source activity.Source, target *Actor, input UserInput) error {
	user := target.User
	if !actor.CanChangeSignIn(target) {
		const message = "You cannot change this for someone with permissions you do not have."
		if input.Email != user.Email {
			return &FieldError{"email", message}
		}
		if input.Password != "" {
			return &FieldError{"password", message}
		}
	}
	if !input.KeepRoles {
		var current []uint64
		for _, role := range target.Roles {
			current = append(current, role.ID)
		}
		if err := checkRoles(ctx, actor, without(input.RoleIDs, current)); err != nil {
			return err
		}
	}

	active := user.IsActive
	if input.IsActive != nil {
		active = *input.IsActive
	}
	values := map[string]any{"name": input.Name, "email": input.Email, "is_active": active}
	if input.Password != "" {
		hash, err := HashPassword(input.Password)
		if err != nil {
			return err
		}
		values["password"] = hash
	}
	staysSuperAdmin := active && slices.ContainsFunc(target.Roles, func(role Role) bool {
		return role.Slug == SuperAdministrator && (input.KeepRoles || slices.Contains(input.RoleIDs, role.ID))
	})

	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if !staysSuperAdmin {
			if err := refuseLastSuperAdmin(tx, user.ID, "role_ids"); err != nil {
				return err
			}
		}
		if _, err := tx.Model(&User{}).Where("id", user.ID).Update(values); err != nil {
			return err
		}
		if !input.KeepRoles {
			if err := SyncRoles(tx, user.ID, input.RoleIDs); err != nil {
				return err
			}
		}

		return activity.Log(tx, source, activity.Change{
			Module: "user", Action: "updated", EntityType: userClass, EntityID: user.ID,
			Old: map[string]any{"name": user.Name, "email": user.Email, "is_active": user.IsActive},
			New: map[string]any{"name": input.Name, "email": input.Email, "is_active": active},
		})
	})
}

func DeleteUser(ctx context.Context, source activity.Source, user *User) error {
	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if err := refuseLastSuperAdmin(tx, user.ID, "role_ids"); err != nil {
			return err
		}
		if err := SyncRoles(tx, user.ID, nil); err != nil {
			return err
		}
		if _, err := tx.Where("id", user.ID).Delete(&User{}); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: "user", Action: "deleted", EntityType: userClass, EntityID: user.ID,
			Old: map[string]any{"name": user.Name, "email": user.Email},
		})
	})
}

// refuseLastSuperAdmin keeps one person who can open every admin page. Call it
// first in the transaction: its lock makes two removals at once take turns.
func refuseLastSuperAdmin(tx orm.Query, userID uint64, field string) error {
	var role []Role
	if err := tx.LockForUpdate().Where("slug", SuperAdministrator).Get(&role); err != nil {
		return err
	}

	var active []uint64
	err := tx.Raw("SELECT users.id FROM users "+
		"INNER JOIN role_user ON role_user.user_id = users.id "+
		"INNER JOIN roles ON roles.id = role_user.role_id AND roles.deleted_at IS NULL "+
		"WHERE roles.slug = ? AND users.is_active = ? AND users.deleted_at IS NULL LIMIT 2", SuperAdministrator, true).Scan(&active)
	if err != nil {
		return err
	}
	if len(active) == 1 && active[0] == userID {
		return &FieldError{field, "This is the only active Super Administrator. Give someone else the role first."}
	}

	return nil
}

func checkRoles(ctx context.Context, actor *Actor, added []uint64) error {
	if len(added) == 0 {
		return nil
	}

	var roles []Role
	if err := query(ctx).With("Permissions").WhereIn("id", support.Anys(added)).Get(&roles); err != nil {
		return err
	}
	for i := range roles {
		if !actor.CanGrant(&roles[i]) {
			return &FieldError{"role_ids", "You cannot give the role " + roles[i].Name + ", because it can do more than you."}
		}
	}

	return nil
}

func SyncPermissions(tx orm.Query, roleID uint64, ids []uint64) error {
	return syncLinks(tx, "permission_role", "role_id", roleID, "permission_id", ids)
}

func SyncRoles(tx orm.Query, userID uint64, ids []uint64) error {
	return syncLinks(tx, "role_user", "user_id", userID, "role_id", ids)
}

// syncLinks makes ids the complete list of the owner's links. The names come from
// the two functions above, never from input.
func syncLinks(tx orm.Query, table, owner string, ownerID uint64, related string, ids []uint64) error {
	var current []uint64
	if err := tx.Table(table).Where(owner, ownerID).Pluck(related, &current); err != nil {
		return err
	}

	if removed := without(current, ids); len(removed) > 0 {
		_, err := tx.Exec("DELETE FROM "+table+" WHERE "+owner+" = ? AND "+related+" IN ?", ownerID, removed)
		if err != nil {
			return err
		}
	}
	for _, id := range without(ids, current) {
		_, err := tx.Exec("INSERT INTO "+table+" ("+owner+", "+related+") VALUES (?, ?)", ownerID, id)
		if err != nil {
			return err
		}
	}

	return nil
}

// without returns the ids that are not in excluded, each one once.
func without(ids, excluded []uint64) []uint64 {
	var rest []uint64
	for _, id := range ids {
		if !slices.Contains(excluded, id) && !slices.Contains(rest, id) {
			rest = append(rest, id)
		}
	}

	return rest
}
