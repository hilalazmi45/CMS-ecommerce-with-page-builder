package tests

import (
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/domain/identity"
)

var adminPages = []string{
	"/admin", "/admin/users", "/admin/users/create", "/admin/roles", "/admin/roles/create", "/admin/media", "/admin/products",
	"/admin/products/create", "/admin/product-categories", "/admin/product-brands", "/admin/cms-pages", "/admin/cms-pages/create",
	"/admin/theme-templates",
}

func TestAdminIsClosedToCustomers(t *testing.T) {
	fresh(t)
	newRole(t, "empty", 50)

	for name, user := range map[string]*identity.User{
		"no role": newUser(t), "customer": newUser(t, "customer"), "role without permissions": newUser(t, "empty"),
	} {
		c := signedIn(t, user)
		for _, path := range adminPages {
			if status := c.get(path).StatusCode; status != http.StatusForbidden {
				t.Fatalf("%s: %s gave %d; want 403", name, path, status)
			}
		}
		c.post("/admin/users", map[string]any{}).hasStatus(t, http.StatusForbidden)
	}

	for _, path := range adminPages {
		newClient(t).get(path).redirectsTo(t, "/login")
	}
}

func TestStaffSeeOnlyWhatTheirRoleAllows(t *testing.T) {
	fresh(t)
	target := newUser(t)

	c := signedIn(t, newUser(t, "order_fulfilment"))
	equal(t, "dashboard", c.get("/admin").page(t).Component, "Admin/Dashboard")
	for _, path := range append(adminPages[1:], "/admin/users/"+target.Ulid+"/edit") {
		status := http.StatusForbidden
		if path == "/admin/products" {
			status = http.StatusOK
		}
		if got := c.get(path).StatusCode; got != status {
			t.Errorf("%s gave %d; want %d", path, got, status)
		}
	}
	c.send("DELETE", "/admin/users/"+target.Ulid, nil).hasStatus(t, http.StatusForbidden)
	c.post("/admin/roles", map[string]any{"name": "Mine", "slug": "mine", "level": 9}).hasStatus(t, http.StatusForbidden)

	admin := signedIn(t, newUser(t, "administrator"))
	for _, path := range adminPages {
		admin.get(path).page(t)
	}
	admin.get("/admin/users/01HZZZZZZZZZZZZZZZZZZZZZZZ/edit").hasStatus(t, http.StatusNotFound)
}

func TestRoleChangesApplyAtOnce(t *testing.T) {
	fresh(t)
	reader := newRole(t, "reader", 6, "catalogue.view")
	newRole(t, "editor", 6, "catalogue.view", "cms.view")
	c := signedIn(t, newUser(t, "reader", "editor"))
	permissions := func() []string {
		var auth identity.AuthResource
		c.get("/admin").prop(t, "auth", &auth)
		return auth.Permissions
	}

	if got, want := permissions(), []string{"catalogue.view", "cms.view"}; !slices.Equal(got, want) {
		t.Fatalf("permissions of both roles = %v; want %v", got, want)
	}
	check(t, identity.SyncPermissions(facades.Orm().Query(), reader.ID, permissionIDs(t, "media.view")))
	if got, want := permissions(), []string{"catalogue.view", "cms.view", "media.view"}; !slices.Equal(got, want) {
		t.Fatalf("permissions after a change = %v; want %v", got, want)
	}
}

func userForm(user *identity.User, changes map[string]any) map[string]any {
	form := map[string]any{"name": user.Name, "email": user.Email, "password": "", "password_confirmation": "", "is_active": true}
	for field, value := range changes {
		form[field] = value
	}

	return form
}

func TestNobodyGivesMoreThanTheyHave(t *testing.T) {
	fresh(t)
	actor := newUser(t, "administrator")
	colleague := newUser(t)
	c := signedIn(t, actor)
	c.home = "/dashboard"
	super, own := roleID(t, "super_administrator"), roleID(t, "administrator")
	// Same rank as an administrator, but with a permission administrators lack.
	strong := newRole(t, "treasurer", 2, "shipping.delete")

	refused := func(t *testing.T, result *response, field string) {
		t.Helper()
		result.redirectsTo(t, "/previous")
		var props struct{ Success, Error string }
		page := c.get("/admin")
		page.prop(t, "flash", &props)
		if props.Error == "" || props.Success != "" {
			t.Fatalf("the refusal was not shown: %+v", props)
		}
		messages := map[string]string{}
		page.prop(t, "errors", &messages)
		equal(t, "message on "+field, messages[field], props.Error)
	}

	t.Run("a new Super Administrator", func(t *testing.T) {
		form := map[string]any{
			"name": "New", "email": "new@example.test", "password": password, "password_confirmation": password, "role_ids": []uint64{super},
		}
		refused(t, c.post("/admin/users", form), "role_ids")
		equal(t, "users with that email", count(t, "users", "email = ?", "new@example.test"), 0)

		// A field spelled differently must not slip past the check either.
		delete(form, "role_ids")
		form["Role_Ids"] = []uint64{super}
		c.post("/admin/users", form).redirectsTo(t, "/admin/users")
	})
	t.Run("themselves", func(t *testing.T) {
		refused(t, c.send("PUT", "/admin/users/"+actor.Ulid, userForm(actor, map[string]any{"role_ids": []uint64{own, super}})), "role_ids")
	})
	t.Run("a colleague", func(t *testing.T) {
		refused(t, c.send("PUT", "/admin/users/"+colleague.Ulid, userForm(colleague, map[string]any{"role_ids": []uint64{super}})), "role_ids")
		refused(t, c.send("PUT", "/admin/users/"+colleague.Ulid, userForm(colleague, map[string]any{"role_ids": []uint64{strong.ID}})), "role_ids")
	})
	equal(t, "Super Administrators", count(t, "role_user", "role_id = ?", super), 0)
	equal(t, "treasurers", count(t, "role_user", "role_id = ?", strong.ID), 0)

	roleForm := func(slug string, level int, permissions ...string) map[string]any {
		return map[string]any{"name": slug, "slug": slug, "level": level, "permission_ids": permissionIDs(t, permissions...)}
	}
	t.Run("a role with a permission they lack", func(t *testing.T) {
		refused(t, c.post("/admin/roles", roleForm("sneaky", 5, "shipping.delete")), "permission_ids")
	})
	t.Run("a role above their own", func(t *testing.T) {
		refused(t, c.post("/admin/roles", roleForm("sneaky", 1, "catalogue.view")), "level")
	})
	equal(t, "sneaky roles", count(t, "roles", "slug = ?", "sneaky"), 0)
	t.Run("an existing role", func(t *testing.T) {
		role := newRole(t, "helper", 6, "catalogue.view")
		refused(t, c.send("PUT", "/admin/roles/"+role.Ulid, roleForm("helper", 6, "catalogue.view", "shipping.delete")), "permission_ids")
		equal(t, "permissions", count(t, "permission_role", "role_id = ?", role.ID), 1)
	})
	t.Run("a system role", func(t *testing.T) {
		var role identity.Role
		check(t, facades.Orm().Query().Where("slug", "customer").FirstOrFail(&role))
		c.send("PUT", "/admin/roles/"+role.Ulid, roleForm("customer", 9, "catalogue.view")).hasStatus(t, http.StatusForbidden)
		c.send("DELETE", "/admin/roles/"+role.Ulid, nil).hasStatus(t, http.StatusForbidden)
	})

	t.Run("taking over a stronger account", func(t *testing.T) {
		boss, treasurer := newUser(t, "super_administrator"), newUser(t, "treasurer")
		takeover := map[string]any{"password": "taken over", "password_confirmation": "taken over"}

		c.send("PUT", "/admin/users/"+boss.Ulid, userForm(boss, takeover)).hasStatus(t, http.StatusForbidden)
		c.send("DELETE", "/admin/users/"+boss.Ulid, nil).hasStatus(t, http.StatusForbidden)
		refused(t, c.send("PUT", "/admin/users/"+treasurer.Ulid, userForm(treasurer, takeover)), "password")
		refused(t, c.send("PUT", "/admin/users/"+treasurer.Ulid, userForm(treasurer, map[string]any{"email": "mine@example.test"})), "email")
		newClient(t).signIn(treasurer.Email, password).redirectsTo(t, "/dashboard")
	})
}

func TestManagingUsers(t *testing.T) {
	fresh(t)
	admin := newUser(t, "administrator")
	c := signedIn(t, admin)
	marketing := roleID(t, "marketing")

	c.post("/admin/users", map[string]any{
		"name": "Sam", "email": "sam@example.test", "password": password, "password_confirmation": password,
		"role_ids": []uint64{marketing}, "is_active": true,
	}).redirectsTo(t, "/admin/users")
	sam, err := identity.FindUser(t.Context(), "email", "sam@example.test")
	check(t, err)
	equal(t, "must change password", sam.MustChangePassword, true)

	var users struct {
		Total int64
		Data  []struct {
			Email string
			Roles []struct{ Slug string }
		}
	}
	list := c.get("/admin/users")
	list.prop(t, "users", &users)
	equal(t, "users", users.Total, 2)
	index := slices.IndexFunc(users.Data, func(user struct {
		Email string
		Roles []struct{ Slug string }
	}) bool {
		return user.Email == "sam@example.test"
	})
	equal(t, "role in the list", users.Data[index].Roles[0].Slug, "marketing")

	path := "/admin/users/" + sam.Ulid
	c.send("PUT", path, userForm(sam, map[string]any{"name": "Samira", "role_ids": []uint64{}, "is_active": false})).redirectsTo(t, "/admin/users")
	equal(t, "name", reload(t, sam).Name, "Samira")
	equal(t, "is active", reload(t, sam).IsActive, false)
	equal(t, "password kept", reload(t, sam).Password, sam.Password)
	equal(t, "roles", count(t, "role_user", "user_id = ?", sam.ID), 0)

	c.send("DELETE", path, nil).redirectsTo(t, "/admin/users")
	equal(t, "message", c.flash().Success, "User deleted successfully.")
	c.get(path+"/edit").hasStatus(t, http.StatusNotFound)

	var entries []activity.Entry
	check(t, facades.Orm().Query().Where("module", "user").OrderBy("id").Find(&entries))
	equal(t, "log entries", len(entries), 3)
	for i, action := range []string{"created", "updated", "deleted"} {
		equal(t, "logged action", entries[i].Action, action)
		equal(t, "logged by", *entries[i].UserID, admin.ID)
		equal(t, "logged entity", *entries[i].EntityType, `App\Models\User`)
	}
	type values struct {
		Name, Email string
		IsActive    bool `json:"is_active"`
	}
	var before, after values
	check(t, json.Unmarshal(entries[1].OldValues, &before))
	check(t, json.Unmarshal(entries[1].NewValues, &after))
	equal(t, "values before", before, values{"Sam", "sam@example.test", true})
	equal(t, "values after", after, values{"Samira", "sam@example.test", false})
}

func TestUserFormMessages(t *testing.T) {
	fresh(t)
	actor := newUser(t, "administrator")
	c := signedIn(t, actor)
	valid := map[string]any{"name": "Sam", "email": "sam@example.test", "password": password, "password_confirmation": password}

	tests := []struct {
		field   string
		value   any
		key     string
		message string
	}{
		{"email", actor.Email, "email", "The email has already been taken."},
		{"password", "short", "password", "The password field must be at least 8 characters."},
		{"role_ids", "all", "role_ids", "The role ids field must be an array."},
		{"role_ids", []any{999999}, "role_ids.0", "The selected role_ids.0 is invalid."},
		{"role_ids", []any{"x"}, "role_ids.0", "The role_ids.0 field must be an integer."},
		{"is_active", "yes", "is_active", "The is active field must be true or false."},
	}
	for _, test := range tests {
		t.Run(test.field, func(t *testing.T) {
			form := map[string]any{}
			for field, value := range valid {
				form[field] = value
			}
			form[test.field] = test.value
			c.post("/admin/users", form).redirectsTo(t, "/previous")
			equal(t, "message", c.errors()[test.key], test.message)
		})
	}
	equal(t, "users", count(t, "users", "1 = 1"), 1)
}

func TestManagingRoles(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "administrator"))
	form := func(changes map[string]any) map[string]any {
		values := map[string]any{"name": "Helper", "slug": "helper", "level": 6, "description": "", "permission_ids": permissionIDs(t, "catalogue.view")}
		for field, value := range changes {
			values[field] = value
		}
		return values
	}

	for field, test := range map[string]struct {
		value   any
		message string
	}{
		"slug":        {"Not A Slug", "The slug field format is invalid."},
		"level":       {100, "The level field must not be greater than 99."},
		"name":        {nil, "The name field is required."},
		"description": {5, "The description field must be a string."},
	} {
		c.post("/admin/roles", form(map[string]any{field: test.value})).redirectsTo(t, "/previous")
		equal(t, "message on "+field, c.errors()[field], test.message)
	}

	c.post("/admin/roles", form(nil)).redirectsTo(t, "/admin/roles")
	c.post("/admin/roles", form(nil))
	equal(t, "message for a taken slug", c.errors()["slug"], "The slug has already been taken.")

	var role identity.Role
	check(t, facades.Orm().Query().Where("slug", "helper").FirstOrFail(&role))
	equal(t, "is a custom role", role.IsCustomRole, true)

	path := "/admin/roles/" + role.Ulid
	c.send("PUT", path, form(map[string]any{"level": 7, "permission_ids": []uint64{}})).redirectsTo(t, "/admin/roles")
	equal(t, "permissions", count(t, "permission_role", "role_id = ?", role.ID), 0)

	c.send("DELETE", path, nil).redirectsTo(t, "/admin/roles")
	equal(t, "live roles", count(t, "roles", "slug = ? AND deleted_at IS NULL", "helper"), 0)
}

// Even a Super Administrator uses the same form rules.
func TestSuperAdministratorMayDoAnything(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "super_administrator"))
	other := newUser(t)

	c.send("PUT", "/admin/users/"+other.Ulid, userForm(other, map[string]any{
		"role_ids": []uint64{roleID(t, "super_administrator")}, "password": "set by the boss", "password_confirmation": "set by the boss",
	})).redirectsTo(t, "/admin/users")
	newClient(t).signIn(other.Email, "set by the boss").redirectsTo(t, "/dashboard")
	equal(t, "Super Administrators", count(t, "role_user", "role_id = ?", roleID(t, "super_administrator")), 2)
}

func TestTheLastSuperAdministratorStays(t *testing.T) {
	fresh(t)
	boss, second := newUser(t, "super_administrator"), newUser(t, "super_administrator")
	active := func(user *identity.User, value bool) {
		t.Helper()
		_, err := facades.Orm().Query().Model(&identity.User{}).Where("id", user.ID).Update("is_active", value)
		check(t, err)
	}
	// Whoever cannot sign in does not count.
	active(second, false)

	var role identity.Role
	check(t, facades.Orm().Query().Where("slug", identity.SuperAdministrator).FirstOrFail(&role))
	c := signedIn(t, boss)
	account, rolePath := "/admin/users/"+boss.Ulid, "/admin/roles/"+role.Ulid
	const only = "This is the only active Super Administrator. Give someone else the role first."

	tests := []struct {
		name, method, path string
		form               map[string]any
		field, message     string
	}{
		{"deleting the account", "DELETE", account, nil, "role_ids", only},
		{"deactivating the account", "PUT", account, userForm(boss, map[string]any{"is_active": false}), "role_ids", only},
		{"giving up the role", "PUT", account, userForm(boss, map[string]any{"role_ids": []uint64{}}), "role_ids", only},
		{"deleting the profile", "DELETE", "/profile", map[string]any{"password": password}, "password", only},
		{"renaming the slug", "PUT", rolePath, map[string]any{"name": "Boss", "slug": "boss", "level": 1}, "slug", "The slug of this role cannot change."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c.send(test.method, test.path, test.form).redirectsTo(t, "/previous")
			equal(t, "message", c.errors()[test.field], test.message)
			c.get("/admin").page(t)
		})
	}
	t.Run("deleting the role", func(t *testing.T) {
		c.send("DELETE", rolePath, nil).hasStatus(t, http.StatusForbidden)
		c.get("/admin").page(t)
	})

	t.Run("other changes", func(t *testing.T) {
		c.send("PUT", account, userForm(boss, map[string]any{"name": "Boss", "role_ids": []uint64{role.ID}})).redirectsTo(t, "/admin/users")
		c.send("PUT", rolePath, map[string]any{"name": "Owner", "slug": role.Slug, "level": 1}).redirectsTo(t, "/admin/roles")
		c.send("DELETE", "/admin/users/"+second.Ulid, nil).redirectsTo(t, "/admin/users")
	})
	t.Run("leaving after someone else has the role", func(t *testing.T) {
		newUser(t, "super_administrator")
		c.send("DELETE", account, nil).redirectsTo(t, "/admin/users")
	})
}

func TestTwoSuperAdministratorsRemoveEachOther(t *testing.T) {
	fresh(t)
	super := roleID(t, "super_administrator")

	for range 5 {
		first, second := newUser(t, "super_administrator"), newUser(t, "super_administrator")
		a, b := signedIn(t, first), signedIn(t, second)

		var wait sync.WaitGroup
		wait.Go(func() { a.send("DELETE", "/admin/users/"+second.Ulid, nil) })
		wait.Go(func() { b.send("PUT", "/admin/users/"+first.Ulid, userForm(first, map[string]any{"is_active": false})) })
		wait.Wait()

		left := count(t, "users", "is_active = ? AND deleted_at IS NULL AND id IN (SELECT user_id FROM role_user WHERE role_id = ?)", true, super)
		equal(t, "active Super Administrators", left, 1)
		_, err := facades.Orm().Query().Exec("DELETE FROM role_user")
		check(t, err)
	}
}
