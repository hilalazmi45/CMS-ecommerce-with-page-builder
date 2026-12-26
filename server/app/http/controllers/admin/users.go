package admin

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/support"
)

const usersPerPage = 25

func ListUsers(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.UserViewAny) {
		return inertia.Forbidden(ctx)
	}

	var users []identity.User
	current, total, err := support.Paginate(ctx, identity.UsersByName(ctx.Request().Origin().Context()), usersPerPage, &users)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	resources := make([]identity.UserResource, 0, len(users))
	for i := range users {
		resources = append(resources, identity.NewUserResource(&users[i]))
	}

	return render(ctx, "Admin/Users/Index", inertia.Props{
		"users": support.NewPage(ctx, resources, current, usersPerPage, total),
	})
}

func NewUser(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.UserCreate) {
		return inertia.Forbidden(ctx)
	}

	return userForm(ctx, "Admin/Users/Create", inertia.Props{})
}

func CreateUser(ctx contractshttp.Context) contractshttp.Response {
	actor := auth.User(ctx)
	if !actor.Can(identity.UserCreate) {
		return inertia.Forbidden(ctx)
	}
	input, err := requests.User(ctx, 0)
	if err != nil {
		return refuse(ctx, err)
	}
	if err := identity.CreateStaff(ctx.Request().Origin().Context(), actor, source(ctx), input); err != nil {
		return refuse(ctx, requests.Taken(err, "email"))
	}

	return done(ctx, "/admin/users", "User created successfully.")
}

func EditUser(ctx contractshttp.Context) contractshttp.Response {
	target, response := targetUser(ctx)
	if response != nil {
		return response
	}
	if !auth.User(ctx).CanUpdateUser(target) {
		return inertia.Forbidden(ctx)
	}

	user := target.User
	user.Roles = target.Roles

	return userForm(ctx, "Admin/Users/Edit", inertia.Props{"user": identity.NewUserResource(&user)})
}

func UpdateUser(ctx contractshttp.Context) contractshttp.Response {
	target, response := targetUser(ctx)
	if response != nil {
		return response
	}
	actor := auth.User(ctx)
	if !actor.CanUpdateUser(target) {
		return inertia.Forbidden(ctx)
	}
	input, err := requests.User(ctx, target.User.ID)
	if err != nil {
		return refuse(ctx, err)
	}
	if err := identity.UpdateUser(ctx.Request().Origin().Context(), actor, source(ctx), target, input); err != nil {
		return refuse(ctx, requests.Taken(err, "email"))
	}

	return done(ctx, "/admin/users", "User updated successfully.")
}

func DeleteUser(ctx contractshttp.Context) contractshttp.Response {
	target, response := targetUser(ctx)
	if response != nil {
		return response
	}
	if !auth.User(ctx).CanDeleteUser(target) {
		return inertia.Forbidden(ctx)
	}
	if err := identity.DeleteUser(ctx.Request().Origin().Context(), source(ctx), &target.User); err != nil {
		return inertia.Fail(ctx, err)
	}

	return done(ctx, "/admin/users", "User deleted successfully.")
}

func userForm(ctx contractshttp.Context, component string, props inertia.Props) contractshttp.Response {
	roles, err := identity.RoleOptions(ctx.Request().Origin().Context())
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	props["roles"] = roles

	return render(ctx, component, props)
}

// targetUser loads the user in the URL; the response is set when there is none.
func targetUser(ctx contractshttp.Context) (*identity.Actor, contractshttp.Response) {
	requestContext := ctx.Request().Origin().Context()

	user, err := identity.FindUser(requestContext, "ulid", ctx.Request().Route("user"))
	if err != nil {
		return nil, inertia.Fail(ctx, err)
	}
	if user == nil {
		return nil, inertia.NotFound(ctx)
	}
	target, err := identity.NewActor(requestContext, user)
	if err != nil {
		return nil, inertia.Fail(ctx, err)
	}

	return target, nil
}
