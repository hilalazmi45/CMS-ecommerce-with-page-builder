package admin

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
)

func ListRoles(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.RoleView) {
		return inertia.Forbidden(ctx)
	}
	roles, err := identity.RolesWithCounts(ctx.Request().Origin().Context())
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return render(ctx, "Admin/Roles/Index", inertia.Props{"roles": roles})
}

func NewRole(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.RoleCreate) {
		return inertia.Forbidden(ctx)
	}

	return roleForm(ctx, "Admin/Roles/Create", inertia.Props{})
}

func CreateRole(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.RoleCreate) {
		return inertia.Forbidden(ctx)
	}

	return saveRole(ctx, &identity.Role{}, "Role created successfully.")
}

func EditRole(ctx contractshttp.Context) contractshttp.Response {
	role, response := targetRole(ctx)
	if response != nil {
		return response
	}
	if !auth.User(ctx).CanUpdateRole(role) {
		return inertia.Forbidden(ctx)
	}

	return roleForm(ctx, "Admin/Roles/Edit", inertia.Props{"role": identity.NewRoleDetail(role)})
}

func UpdateRole(ctx contractshttp.Context) contractshttp.Response {
	role, response := targetRole(ctx)
	if response != nil {
		return response
	}
	if !auth.User(ctx).CanUpdateRole(role) {
		return inertia.Forbidden(ctx)
	}

	return saveRole(ctx, role, "Role updated successfully.")
}

func DeleteRole(ctx contractshttp.Context) contractshttp.Response {
	role, response := targetRole(ctx)
	if response != nil {
		return response
	}
	if !auth.User(ctx).CanDeleteRole(role) {
		return inertia.Forbidden(ctx)
	}
	if err := identity.DeleteRole(ctx.Request().Origin().Context(), source(ctx), role); err != nil {
		return inertia.Fail(ctx, err)
	}

	return done(ctx, "/admin/roles", "Role deleted successfully.")
}

func saveRole(ctx contractshttp.Context, role *identity.Role, message string) contractshttp.Response {
	input, err := requests.Role(ctx, role.ID)
	if err != nil {
		return refuse(ctx, err)
	}
	if err := identity.SaveRole(ctx.Request().Origin().Context(), auth.User(ctx), source(ctx), role, input); err != nil {
		return refuse(ctx, requests.Taken(err, "slug"))
	}

	return done(ctx, "/admin/roles", message)
}

func roleForm(ctx contractshttp.Context, component string, props inertia.Props) contractshttp.Response {
	permissions, err := identity.AllPermissions(ctx.Request().Origin().Context())
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	props["permissions"], props["permissionGroups"] = permissions, identity.RegistryByModule()

	return render(ctx, component, props)
}

// targetRole loads the role in the URL; the response is set when there is none.
func targetRole(ctx contractshttp.Context) (*identity.Role, contractshttp.Response) {
	role, err := identity.FindRole(ctx.Request().Origin().Context(), ctx.Request().Route("role"))
	if err != nil {
		return nil, inertia.Fail(ctx, err)
	}
	if role == nil {
		return nil, inertia.NotFound(ctx)
	}

	return role, nil
}
