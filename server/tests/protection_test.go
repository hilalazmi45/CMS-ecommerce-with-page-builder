package tests

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/identity"
	apphttp "visual-commerce/app/http"
	"visual-commerce/config"
	"visual-commerce/database/seeders"
)

func TestPublicFormsAreRateLimited(t *testing.T) {
	fresh(t)

	for path, allowed := range map[string]int{
		"/register": 10, "/forgot-password": 5, "/reset-password": 5, "/login": 30, "/cart/add": 30,
	} {
		t.Run(path, func(t *testing.T) {
			c := newClient(t)
			for attempt := range allowed {
				// A made-up address in this header must not start a new count.
				c.headers["X-Forwarded-For"] = "203.0.113." + string(rune('1'+attempt%9))
				if status := c.post(path, map[string]any{"email": "x"}).StatusCode; status == http.StatusTooManyRequests {
					t.Fatalf("attempt %d was refused already", attempt+1)
				}
			}
			result := c.post(path, map[string]any{"email": "x"})
			result.hasStatus(t, http.StatusTooManyRequests)
			if result.Header.Get("Retry-After") == "" {
				t.Fatal("there is no Retry-After header")
			}
			if newClient(t).post(path, map[string]any{"email": "x"}).StatusCode == http.StatusTooManyRequests {
				t.Fatal("another visitor was refused too")
			}
		})
	}
}

// The limits of routes that are still to be ported are checked as soon as they exist.
func TestOpenRoutesHaveALimit(t *testing.T) {
	fresh(t)
	mustHaveLimit := []string{"storefront.search", "storefront.search.suggest", "checkout.shipping-methods"}
	needNoLimit := []string{"/logout", "/profile"}

	for _, route := range facades.Route().GetRoutes() {
		if route.Method == "STATIC" || strings.HasPrefix(route.Path, "/admin") || slices.Contains(needNoLimit, route.Path) {
			continue
		}
		for method := range strings.SplitSeq(route.Method, "|") {
			reading := method == http.MethodGet || method == http.MethodHead
			if reading && !slices.Contains(mustHaveLimit, route.Name) {
				continue
			}
			result := newClient(t).send(method, route.Path, nil)
			if result.Header.Get("Location") == appURL+"/login" {
				result = signedIn(t, newUser(t)).send(method, route.Path, nil)
			}
			if result.Header.Get("X-RateLimit-Limit") == "" {
				t.Errorf("%s %s has no rate limit", method, route.Path)
			}
		}
	}
}

func TestEveryResponseHasSecurityHeaders(t *testing.T) {
	fresh(t)
	c := newClient(t)

	for name, result := range map[string]*response{
		"page": c.get("/login"), "redirect": c.get("/dashboard"), "missing page": c.get("/no-such-page"),
		"missing file": c.get("/build/none.js"), "refused form": c.do("POST", "/login", nil, nil),
	} {
		for header, want := range map[string]string{
			"X-Content-Type-Options":    "nosniff",
			"X-Frame-Options":           "SAMEORIGIN",
			"Referrer-Policy":           "strict-origin-when-cross-origin",
			"Content-Security-Policy":   "base-uri 'self'; frame-ancestors 'self'; object-src 'none'",
			"Strict-Transport-Security": "",
		} {
			equal(t, name+": "+header, result.Header.Get(header), want)
		}
	}
}

func TestProductionUsesHTTPSOnly(t *testing.T) {
	fresh(t)
	settings := map[string]string{"APP_ENV": "production", "APP_URL": "https://shop.test", "SESSION_SECURE_COOKIE": "null"}
	previous := handler
	t.Cleanup(func() {
		for name := range settings {
			check(t, os.Setenv(name, map[string]string{
				"APP_ENV": "testing", "APP_URL": appURL, "SESSION_SECURE_COOKIE": "false",
			}[name]))
		}
		config.Boot()
		handler = previous
	})
	for name, value := range settings {
		check(t, os.Setenv(name, value))
	}
	config.Boot()

	var err error
	handler, err = apphttp.Handler()
	check(t, err)
	result := newClient(t).get("/login")

	equal(t, "Strict-Transport-Security", result.Header.Get("Strict-Transport-Security"), "max-age=31536000")
	cookies := result.Cookies()
	equal(t, "cookies", len(cookies), 2)
	for _, cookie := range cookies {
		equal(t, cookie.Name+" is Secure", cookie.Secure, true)
	}
}

func TestDeactivatedUserIsSignedOut(t *testing.T) {
	fresh(t)
	user := newUser(t, "administrator")
	c := signedIn(t, user)
	c.get("/admin").page(t)

	setUser(t, user, "is_active", false)
	c.get("/admin").redirectsTo(t, "/login")
	equal(t, "user", c.user(), "")

	c.home = "/login"
	c.signIn(user.Email, password).redirectsTo(t, "/previous")
	equal(t, "message", c.errors()["email"], "These credentials do not match our records.")

	setUser(t, user, "is_active", true)
	equal(t, "user of the old session", c.user(), "")
}

func TestDeletedUserIsSignedOut(t *testing.T) {
	fresh(t)
	user := newUser(t)
	c := signedIn(t, user)

	_, err := facades.Orm().Query().Where("id", user.ID).Delete(&identity.User{})
	check(t, err)
	equal(t, "user", c.user(), "")
}

func TestSeededRolesCanDoTheirJob(t *testing.T) {
	fresh(t)

	for slug, permissions := range map[string]int64{
		"super_administrator": int64(len(identity.Registry)), "customer": 0,
	} {
		equal(t, slug+" permissions", count(t, "permission_role", "role_id = ?", roleID(t, slug)), permissions)
	}

	for slug, ability := range map[string]identity.Ability{
		"administrator": identity.UserCreate, "catalogue_manager": identity.ProductCreate, "inventory_manager": identity.InventoryAdjust,
		"order_fulfilment": identity.OrderUpdateStatus, "marketing": identity.CouponCreate, "customer_service": identity.OrderAddNote,
	} {
		user := newUser(t, slug)
		actor, err := identity.NewActor(t.Context(), user)
		check(t, err)
		equal(t, slug+" can do "+string(ability), actor.Can(ability), true)
		signedIn(t, user).get("/admin").page(t)
	}
}

func TestSeedingRestoresADeletedRole(t *testing.T) {
	fresh(t)
	super := roleID(t, "super_administrator")
	_, err := facades.Orm().Query().Where("id", super).Delete(&identity.Role{})
	check(t, err)

	check(t, seeders.Roles{}.Run())
	equal(t, "restored role", roleID(t, "super_administrator"), super)
}

func TestFirstAdministrator(t *testing.T) {
	fresh(t)
	seed := func(email, password string) error {
		facades.Config().Add("seeder", map[string]any{"admin_name": "Owner", "admin_email": email, "admin_password": password})
		return seeders.SuperAdmin{}.Run()
	}

	check(t, seed("", ""))
	equal(t, "accounts without settings", count(t, "users", "1 = 1"), 0)
	if seed("owner@example.test", "short") == nil {
		t.Fatal("a short password was accepted")
	}
	equal(t, "accounts with a short password", count(t, "users", "1 = 1"), 0)

	const first, second = "from the settings", "chosen by the owner"
	check(t, seed("owner@example.test", first))
	check(t, seed("owner@example.test", "another password"))
	equal(t, "accounts", count(t, "users", "1 = 1"), 1)

	c := newClient(t)
	result := c.signIn("owner@example.test", first)
	location := strings.TrimPrefix(result.Header.Get("Location"), appURL)
	if !strings.HasPrefix(location, "/reset-password/") {
		t.Fatalf("the first sign-in led to %q", location)
	}
	form := c.get(location)
	messages := map[string]string{}
	form.prop(t, "errors", &messages)
	equal(t, "message", messages["password"], "Please choose a new password before you continue.")
	equal(t, "user before choosing a password", c.user(), "")
	c.get("/admin").redirectsTo(t, "/login")

	var token string
	form.prop(t, "token", &token)
	choose := func(password string) *response {
		return c.post("/reset-password", map[string]any{
			"token": token, "email": "owner@example.test", "password": password, "password_confirmation": password,
		})
	}
	choose(first).redirectsTo(t, "/previous")
	equal(t, "message for the same password", c.errors()["password"], "Please choose a password you have not used here before.")
	choose(second).redirectsTo(t, "/login")

	c.signIn("owner@example.test", first).redirectsTo(t, "/previous")
	c.signIn("owner@example.test", second)
	c.home = "/dashboard"
	c.get("/admin").page(t)

	// Being told to change the password later also ends the session.
	_, err := facades.Orm().Query().Exec("UPDATE users SET must_change_password = ?", true)
	check(t, err)
	c.get("/admin").redirectsTo(t, "/login")
}
