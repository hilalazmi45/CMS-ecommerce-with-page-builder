package tests

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/support"
)

func TestSignInAndOut(t *testing.T) {
	fresh(t)
	user := newUser(t)

	c := newClient(t)
	equal(t, "user before signing in", c.user(), "")

	c.signIn(user.Email, password).redirectsTo(t, "/dashboard")
	equal(t, "user after signing in", c.user(), user.Email)
	c.get("/login").redirectsTo(t, "/dashboard")

	c.post("/logout", nil).redirectsTo(t, "")
	equal(t, "user after signing out", c.user(), "")
	c.get("/dashboard").redirectsTo(t, "/login")
}

func TestAccountScreens(t *testing.T) {
	fresh(t)
	guest, user := newClient(t), signedIn(t, newUser(t))

	for _, test := range []struct {
		c               *client
		path, component string
	}{
		{guest, "/login", "Auth/Login"},
		{guest, "/register", "Auth/Register"},
		{guest, "/forgot-password", "Auth/ForgotPassword"},
		{guest, "/reset-password/any-token", "Auth/ResetPassword"},
		{user, "/verify-email", "Auth/VerifyEmail"},
		{user, "/confirm-password", "Auth/ConfirmPassword"},
		{user, "/dashboard", "Dashboard"},
		{user, "/profile", "Profile/Edit"},
	} {
		equal(t, test.path, test.c.get(test.path).page(t).Component, test.component)
	}
}

func TestSignInRefusals(t *testing.T) {
	fresh(t)
	user := newUser(t)
	const wrong = "These credentials do not match our records."

	tests := []struct {
		name  string
		form  map[string]any
		field string
		want  string
	}{
		{"wrong password", map[string]any{"email": user.Email, "password": "nope"}, "email", wrong},
		{"unknown email", map[string]any{"email": "nobody@example.test", "password": password}, "email", wrong},
		{"no email", map[string]any{"password": password}, "email", "The email field is required."},
		{"blank email", map[string]any{"email": "  ", "password": password}, "email", "The email field is required."},
		{"bad email", map[string]any{"email": "not-an-email", "password": password}, "email", "The email field must be a valid email address."},
		{"list as email", map[string]any{"email": []string{user.Email}, "password": password}, "email", "The email field must be a string."},
		{"no password", map[string]any{"email": user.Email}, "password", "The password field is required."},
		{"object as password", map[string]any{"email": user.Email, "password": map[string]any{"a": 1}}, "password", "The password field must be a string."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := newClient(t)
			c.post("/login", test.form).redirectsTo(t, "/previous")
			equal(t, "message", c.errors()[test.field], test.want)
			equal(t, "user", c.user(), "")
		})
	}
}

func TestSignInReturnsToTheIntendedPage(t *testing.T) {
	fresh(t)
	c := newClient(t)

	c.get("/profile?tab=1").redirectsTo(t, "/login")
	c.signIn(newUser(t).Email, password).redirectsTo(t, "/profile?tab=1")
}

func TestGuestAskingForJSONGetsNoRedirect(t *testing.T) {
	fresh(t)
	result := newClient(t).do("GET", "/profile", nil, map[string]string{"Accept": "application/json"})

	result.hasStatus(t, 401)
	equal(t, "body", result.body, `{"message":"Unauthenticated."}`)
}

func TestGuessingPasswordsIsStopped(t *testing.T) {
	fresh(t)
	user := newUser(t)

	t.Run("one after another", func(t *testing.T) {
		c := newClient(t)
		for range 5 {
			c.signIn(user.Email, "wrong")
		}
		// Another spelling of the same address does not start a new count.
		c.signIn(strings.ToUpper(user.Email), password).redirectsTo(t, "/previous")
		if message := c.errors()["email"]; !regexp.MustCompile(`^Too many login attempts\. Please try again in \d+ seconds\.$`).MatchString(message) {
			t.Fatalf("message = %q", message)
		}
		equal(t, "user", c.user(), "")
	})

	t.Run("all at once", func(t *testing.T) {
		c := newClient(t)
		c.get("/login")

		var passed, wait = make(chan bool, 20), sync.WaitGroup{}
		for range 20 {
			wait.Go(func() {
				one := newClient(t)
				one.address = c.address
				one.signIn(user.Email, "wrong")
				passed <- one.errors()["email"] == "These credentials do not match our records."
			})
		}
		wait.Wait()
		close(passed)

		checked := 0
		for wasChecked := range passed {
			if wasChecked {
				checked++
			}
		}
		equal(t, "passwords checked", checked, 5)
	})

	t.Run("a right password clears the count", func(t *testing.T) {
		c := newClient(t)
		for range 4 {
			c.signIn(user.Email, "wrong")
		}
		c.signIn(user.Email, password).redirectsTo(t, "/dashboard")
		c.post("/logout", nil)
		c.signIn(user.Email, "wrong")
		c.signIn(user.Email, password).redirectsTo(t, "/dashboard")
	})
}

func TestRememberMe(t *testing.T) {
	fresh(t)
	user := newUser(t)

	remembered := func(t *testing.T) (*client, string) {
		c := newClient(t)
		c.post("/login", map[string]any{"email": user.Email, "password": password, "remember": true}).redirectsTo(t, "/dashboard")
		cookie := c.cookie("remember_web")
		if cookie == "" {
			t.Fatal("no remember cookie was sent")
		}

		return c, cookie
	}
	visitWith := func(t *testing.T, cookie string) string {
		c := newClient(t)
		c.setCookie("remember_web", cookie)
		return c.user()
	}

	t.Run("signs in without a session", func(t *testing.T) {
		_, cookie := remembered(t)
		equal(t, "user", visitWith(t, cookie), user.Email)
	})
	t.Run("is not set unless asked for", func(t *testing.T) {
		equal(t, "cookie", signedIn(t, user).cookie("remember_web"), "")
	})
	t.Run("cannot be made up", func(t *testing.T) {
		other := newUser(t)
		_, cookie := remembered(t)
		value, err := url.QueryUnescape(cookie)
		check(t, err)
		parts := strings.Split(value, "|")

		for _, forged := range []string{
			fmt.Sprintf("%d|%s|%s", other.ID, parts[1], parts[2]),
			parts[0] + "|" + parts[1] + "|",
			parts[0] + "|" + parts[1],
			parts[0] + "||" + parts[2],
			"|||", "x|y|z",
		} {
			equal(t, "user with "+forged, visitWith(t, url.QueryEscape(forged)), "")
		}
	})
	t.Run("ends when signing out", func(t *testing.T) {
		c, cookie := remembered(t)
		c.post("/logout", nil).redirectsTo(t, "")
		equal(t, "cookie", c.cookie("remember_web"), "")
		equal(t, "user with a copied cookie", visitWith(t, cookie), "")
	})
	t.Run("ends with a new password", func(t *testing.T) {
		_, cookie := remembered(t)
		check(t, identity.ChangeOwnPassword(t.Context(), user, password))
		equal(t, "user", visitWith(t, cookie), "")
	})
	t.Run("ends when deactivated", func(t *testing.T) {
		_, cookie := remembered(t)
		setUser(t, user, "is_active", false)
		equal(t, "user", visitWith(t, cookie), "")
	})
}

func setUser(t *testing.T, user *identity.User, column string, value any) {
	t.Helper()
	_, err := facades.Orm().Query().Model(&identity.User{}).Where("id", user.ID).Update(column, value)
	check(t, err)
}

func TestSessionChangesAtSignInAndOut(t *testing.T) {
	fresh(t)
	user := newUser(t)
	const cookie = "visual-commerce-session"

	c := newClient(t)
	c.get("/login")
	before, token := c.cookie(cookie), c.cookie("XSRF-TOKEN")
	c.signIn(user.Email, password)
	during := c.cookie(cookie)

	if during == before || c.cookie("XSRF-TOKEN") == token {
		t.Fatal("the session ID or the CSRF token stayed the same")
	}
	equal(t, "rows of the old session", count(t, "sessions", "id = ?", before), 0)
	equal(t, "rows that name the user", count(t, "sessions", "id = ? AND user_id = ? AND ip_address = ?", during, user.ID, c.address), 1)

	// Whoever planted the first session ID gets nothing from it.
	thief := newClient(t)
	thief.setCookie(cookie, before)
	equal(t, "user with the planted ID", thief.user(), "")

	c.post("/logout", nil)
	thief.setCookie(cookie, during)
	equal(t, "user with the signed-out ID", thief.user(), "")
}

func TestFormsNeedTheCSRFToken(t *testing.T) {
	fresh(t)
	user := newUser(t)
	c := newClient(t)
	c.get("/login")

	for name, token := range map[string]string{"missing": "", "wrong": strings.Repeat("x", 40)} {
		result := c.do("POST", "/login", strings.NewReader(`{"email":"`+user.Email+`","password":"`+password+`"}`),
			map[string]string{"Content-Type": "application/json", "X-XSRF-TOKEN": token, "Sec-Fetch-Site": "cross-site"})
		equal(t, name+" token", result.StatusCode, 419)
	}
	equal(t, "user", c.user(), "")
}

func TestRegister(t *testing.T) {
	fresh(t)
	form := map[string]any{
		"name": "  Ana  ", "email": "ana@example.test", "password": password, "password_confirmation": password,
		// None of these may be set by a visitor.
		"is_active": false, "must_change_password": true, "role_ids": []uint64{roleID(t, "super_administrator")}, "Role_IDs": []int{1},
	}

	c := newClient(t)
	c.post("/register", form).redirectsTo(t, "/dashboard")
	equal(t, "user", c.user(), "ana@example.test")

	user, err := identity.FindUser(t.Context(), "email", "ana@example.test")
	check(t, err)
	equal(t, "name", user.Name, "Ana")
	equal(t, "is active", user.IsActive, true)
	equal(t, "roles", count(t, "role_user", "user_id = ?", user.ID), 0)
	if !strings.HasPrefix(user.Password, "$2y$") || !identity.CheckPassword(password, user.Password) {
		t.Fatalf("the stored password %q is not a hash Laravel accepts", user.Password[:4])
	}
}

func TestRegisterRefusals(t *testing.T) {
	fresh(t)
	taken := newUser(t)

	tests := []struct{ name, field, value, message string }{
		{"no name", "name", "", "The name field is required."},
		{"long name", "name", strings.Repeat("a", 256), "The name field must not be greater than 255 characters."},
		{"capitals", "email", "Ana@example.test", "The email field must be lowercase."},
		{"bad email", "email", "ana", "The email field must be a valid email address."},
		{"taken email", "email", taken.Email, "The email has already been taken."},
		{"short password", "password", "short", "The password field must be at least 8 characters."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			form := map[string]any{"name": "Ana", "email": "ana@example.test", "password": password}
			form[test.field] = test.value
			form["password_confirmation"] = form["password"]

			c := newClient(t)
			c.post("/register", form).redirectsTo(t, "/previous")
			equal(t, "message", c.errors()[test.field], test.message)
		})
	}

	c := newClient(t)
	c.post("/register", map[string]any{"name": "Ana", "email": "ana@example.test", "password": password, "password_confirmation": "other"})
	equal(t, "message", c.errors()["password"], "The password field confirmation does not match.")
	equal(t, "users", count(t, "users", "1 = 1"), 1)
}

// resetLink asks for a reset email and returns the path of the link in it.
func resetLink(t *testing.T, c *client, email string) string {
	t.Helper()
	c.post("/forgot-password", map[string]any{"email": email}).redirectsTo(t, "/previous")
	sent := facades.Mail().Fake().Sent()
	if len(sent) == 0 {
		t.Fatalf("no email was sent: %v", c.errors())
	}
	message := sent[len(sent)-1]
	equal(t, "subject", message.Subject, "Reset Password Notification")
	equal(t, "recipient", message.To[0], email)

	link := regexp.MustCompile(regexp.QuoteMeta(appURL) + `(/reset-password/\S+)`).FindStringSubmatch(message.Text)
	if link == nil || !strings.Contains(message.Html, "Reset Password") {
		t.Fatalf("the email has no link: %s", message.Text)
	}

	return link[1]
}

func TestPasswordReset(t *testing.T) {
	fresh(t)
	user := newUser(t)
	const newPassword = "an even better one"

	c := newClient(t)
	link := resetLink(t, c, user.Email)

	var token, email string
	form := c.get(link)
	form.prop(t, "token", &token)
	form.prop(t, "email", &email)
	equal(t, "email on the form", email, user.Email)
	equal(t, "readable tokens in the database", count(t, "password_reset_tokens", "token = ?", token), 0)

	send := func(token string) string {
		c.post("/reset-password", map[string]any{
			"token": token, "email": email, "password": newPassword, "password_confirmation": newPassword,
		})
		return c.errors()["email"]
	}
	equal(t, "message for a made-up token", send(strings.Repeat("a", 64)), "This password reset token is invalid.")
	equal(t, "message for the real token", send(token), "")
	equal(t, "message for a second use", send(token), "This password reset token is invalid.")

	c.signIn(user.Email, password).redirectsTo(t, "/previous")
	c.signIn(user.Email, newPassword).redirectsTo(t, "/dashboard")
}

func TestPasswordResetLimits(t *testing.T) {
	fresh(t)
	user := newUser(t)
	c := newClient(t)

	c.post("/forgot-password", map[string]any{"email": "nobody@example.test"})
	equal(t, "unknown email", c.errors()["email"], "We can't find a user with that email address.")

	link := resetLink(t, c, user.Email)
	c.post("/forgot-password", map[string]any{"email": user.Email})
	equal(t, "asking again at once", c.errors()["email"], "Please wait before retrying.")

	_, err := facades.Orm().Query().Exec("UPDATE password_reset_tokens SET created_at = ?", support.NewTime(time.Now().Add(-61*time.Minute)))
	check(t, err)
	token, _, _ := strings.Cut(strings.TrimPrefix(link, "/reset-password/"), "?")
	c.post("/reset-password", map[string]any{
		"token": token, "email": user.Email, "password": "something new", "password_confirmation": "something new",
	})
	equal(t, "expired link", c.errors()["email"], "This password reset token is invalid.")
}

func TestConfirmAndChangePassword(t *testing.T) {
	fresh(t)
	user := newUser(t)
	c := signedIn(t, user)

	c.post("/confirm-password", map[string]any{"password": "wrong"})
	equal(t, "wrong confirmation", c.errors()["password"], "The provided password is incorrect.")
	c.post("/confirm-password", map[string]any{"password": password}).redirectsTo(t, "/dashboard")

	change := func(current, next string) *response {
		return c.send("PUT", "/password", map[string]any{"current_password": current, "password": next, "password_confirmation": next})
	}
	change("wrong", "a new password")
	equal(t, "wrong current password", c.errors()["current_password"], "The password is incorrect.")
	change(password, "a new password").redirectsTo(t, "/previous")
	equal(t, "still signed in as", c.user(), user.Email)
	signIn := newClient(t).signIn(user.Email, "a new password")
	signIn.redirectsTo(t, "/dashboard")
}

func TestProfile(t *testing.T) {
	fresh(t)
	user, other := newUser(t), newUser(t)
	setUser(t, user, "email_verified_at", support.Now())
	c := signedIn(t, user)

	c.send("PATCH", "/profile", map[string]any{"name": "New Name", "email": user.Email}).redirectsTo(t, "/profile")
	equal(t, "name", reload(t, user).Name, "New Name")
	equal(t, "still verified", reload(t, user).EmailVerifiedAt.Valid, true)

	c.send("PATCH", "/profile", map[string]any{"name": "New Name", "email": other.Email})
	equal(t, "taken email", c.errors()["email"], "The email has already been taken.")

	c.send("PATCH", "/profile", map[string]any{"name": "New Name", "email": "new@example.test"}).redirectsTo(t, "/profile")
	equal(t, "verified after a new email", reload(t, user).EmailVerifiedAt.Valid, false)

	c.send("DELETE", "/profile", map[string]any{"password": "wrong"})
	equal(t, "wrong password", c.errors()["password"], "The password is incorrect.")
	c.send("DELETE", "/profile", map[string]any{"password": password}).redirectsTo(t, "")
	equal(t, "user", c.user(), "")
	newClient(t).signIn("new@example.test", password).redirectsTo(t, "/previous")
}

func TestEmailVerification(t *testing.T) {
	fresh(t)
	user := newUser(t)
	c := signedIn(t, user)

	c.post("/email/verification-notification", nil).redirectsTo(t, "/previous")
	message := facades.Mail().Fake().Sent()[0]
	equal(t, "subject", message.Subject, "Verify Email Address")
	link := regexp.MustCompile(regexp.QuoteMeta(appURL) + `(/verify-email/\S+)`).FindStringSubmatch(message.Text)[1]

	expires := regexp.MustCompile(`expires=(\d+)`).FindStringSubmatch(link)[1]
	c.get(strings.Replace(link, expires, expires+"0", 1)).hasStatus(t, 403)
	c.get(strings.Replace(link, "signature=", "signature=0", 1)).hasStatus(t, 403)
	signedIn(t, newUser(t)).get(link).hasStatus(t, 403)
	setUser(t, user, "email", "moved@example.test")
	c.get(link).hasStatus(t, 403)
	setUser(t, user, "email", user.Email)
	equal(t, "verified", reload(t, user).EmailVerifiedAt.Valid, false)

	c.get(link).redirectsTo(t, "/dashboard?verified=1")
	equal(t, "verified", reload(t, user).EmailVerifiedAt.Valid, true)
}
