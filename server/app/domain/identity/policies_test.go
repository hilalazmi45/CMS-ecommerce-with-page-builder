package identity

import "testing"

func actor(id uint64, slug string, level uint, permissions ...string) *Actor {
	actor := &Actor{User: User{ID: id}, Permissions: permissions}
	if slug != "" {
		actor.Roles = []Role{{Slug: slug, Level: level}}
	}

	return actor
}

func TestCan(t *testing.T) {
	var guest *Actor

	tests := []struct {
		name  string
		actor *Actor
		want  bool
	}{
		{"guest", guest, false},
		{"no role", actor(1, "", 0), false},
		{"other permission", actor(1, "marketing", 6, "cms.view"), false},
		{"permission", actor(1, "manager", 5, "catalogue.create"), true},
		{"super administrator without permissions", actor(1, SuperAdministrator, 1), true},
	}
	for _, test := range tests {
		if got := test.actor.Can(ProductCreate); got != test.want {
			t.Errorf("%s: Can = %v; want %v", test.name, got, test.want)
		}
	}
	if guest.IsStaff() || actor(1, "customer", 9).IsStaff() || !actor(1, "manager", 5, "cms.view").IsStaff() {
		t.Error("IsStaff must need at least one permission")
	}
}

func TestRolePolicy(t *testing.T) {
	admin := actor(1, "administrator", 2, "role.update_custom", "role.delete_custom")
	super := actor(2, SuperAdministrator, 1)

	tests := []struct {
		name  string
		actor *Actor
		role  Role
		want  bool
	}{
		{"custom role below", admin, Role{Level: 5}, true},
		{"custom role at the same level", admin, Role{Level: 2}, true},
		{"custom role above", admin, Role{Level: 1}, false},
		{"system role", admin, Role{Level: 5, IsSystemRole: true}, false},
		{"without the permission", actor(3, "marketing", 2), Role{Level: 5}, false},
		{"super administrator", super, Role{Level: 1, IsSystemRole: true}, true},
	}
	for _, test := range tests {
		if update, remove := test.actor.CanUpdateRole(&test.role), test.actor.CanDeleteRole(&test.role); update != test.want || remove != test.want {
			t.Errorf("%s: update = %v, delete = %v; want %v", test.name, update, remove, test.want)
		}
	}
}

func TestUserPolicy(t *testing.T) {
	admin := actor(1, "administrator", 2, "user.view_all", "user.update", "user.delete")
	super, customer := actor(2, SuperAdministrator, 1), actor(3, "", 0)

	tests := []struct {
		name                 string
		actor, target        *Actor
		view, update, remove bool
	}{
		{"customer", admin, customer, true, true, true},
		{"same level", admin, actor(4, "administrator", 2), true, true, true},
		{"themselves", admin, admin, true, true, false},
		{"someone above", admin, super, true, false, false},
		{"a customer looks at themselves", customer, customer, true, false, false},
		{"a customer looks at others", customer, admin, false, false, false},
		{"super administrator", super, admin, true, true, true},
	}
	for _, test := range tests {
		view, update, remove := test.actor.CanViewUser(test.target), test.actor.CanUpdateUser(test.target), test.actor.CanDeleteUser(test.target)
		if view != test.view || update != test.update || remove != test.remove {
			t.Errorf("%s: view, update, delete = %v, %v, %v; want %v, %v, %v", test.name, view, update, remove, test.view, test.update, test.remove)
		}
	}
}
