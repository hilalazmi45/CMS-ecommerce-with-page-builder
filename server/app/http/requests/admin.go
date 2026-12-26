package requests

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/identity"
)

// User validates the admin's user form; userID is 0 for a new user.
func User(ctx contractshttp.Context, userID uint64) (identity.UserInput, error) {
	passwordRule := "required|" + minPassword + "|confirmed"
	if userID != 0 {
		passwordRule = "nullable|" + minPassword + "|confirmed"
	}

	var form struct {
		Name     string   `form:"name"`
		Email    string   `form:"email"`
		Password string   `form:"password"`
		IsActive bool     `form:"is_active"`
		RoleIDs  []uint64 `form:"role_ids"`
	}
	err := validate(ctx, map[string]string{
		"name":       nameRule,
		"email":      "required|email|max:255|" + uniqueExcept("users", "email", userID),
		"password":   passwordRule,
		"role_ids":   "nullable|array",
		"role_ids.*": "integer|exists:roles,id",
		"is_active":  "true_or_false",
	}, &form)

	input := identity.UserInput{
		Name: form.Name, Email: form.Email, Password: form.Password, RoleIDs: form.RoleIDs, KeepRoles: !sent(ctx, "role_ids"),
	}
	if sent(ctx, "is_active") {
		input.IsActive = &form.IsActive
	}

	return input, err
}

// Role validates the admin's role form; roleID is 0 for a new role.
func Role(ctx contractshttp.Context, roleID uint64) (identity.RoleInput, error) {
	var form struct {
		Name          string   `form:"name"`
		Slug          string   `form:"slug"`
		Description   *string  `form:"description"`
		Level         uint     `form:"level"`
		PermissionIDs []uint64 `form:"permission_ids"`
	}
	err := validate(ctx, map[string]string{
		"name":             nameRule,
		"slug":             "required|string|max:100|" + uniqueExcept("roles", "slug", roleID) + "|regex:^[a-z0-9_]+$",
		"description":      "nullable|string|max:1000",
		"level":            "required|integer|min:1|max:99",
		"permission_ids":   "nullable|array",
		"permission_ids.*": "integer|exists:permissions,id",
	}, &form)

	return identity.RoleInput{
		Name: form.Name, Slug: form.Slug, Description: form.Description, Level: form.Level,
		PermissionIDs: form.PermissionIDs, KeepPermissions: !sent(ctx, "permission_ids"),
	}, err
}
