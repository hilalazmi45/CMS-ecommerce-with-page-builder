package tests

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/http/session"
)

const sessionCookie = "visual-commerce-session"

func TestSessionSurvivesADatabaseFailure(t *testing.T) {
	fresh(t)
	user := newUser(t)
	c := signedIn(t, user)
	id := c.cookie(sessionCookie)

	rename := func(from, to string) {
		_, err := facades.Orm().Query().Exec("ALTER TABLE " + from + " RENAME TO " + to)
		check(t, err)
	}
	rename("sessions", "sessions_away")
	status := c.get("/dashboard").StatusCode
	rename("sessions_away", "sessions")

	equal(t, "status without the table", status, http.StatusServiceUnavailable)
	equal(t, "session cookie", c.cookie(sessionCookie), id)
	equal(t, "user afterwards", c.user(), user.Email)
}

// A slow request that began before signing out must not bring the session back.
func TestSignedOutSessionStaysGone(t *testing.T) {
	fresh(t)
	user := newUser(t)
	c := signedIn(t, user)
	id := c.cookie(sessionCookie)

	slow := newClient(t)
	slow.setCookie(sessionCookie, id)
	reached, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	facades.Route().Middleware(session.Start{}).Get("/slow", func(ctx contractshttp.Context) contractshttp.Response {
		close(reached)
		<-release
		return ctx.Response().NoContent()
	})
	go func() {
		defer close(finished)
		slow.get("/slow")
	}()
	<-reached
	c.post("/logout", nil).redirectsTo(t, "/")
	close(release)
	<-finished

	equal(t, "rows of the signed-out session", count(t, "sessions", "id = ?", id), 0)
}

func TestExpiredSessions(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t))
	age := func(minutes int) {
		_, err := facades.Orm().Query().Exec("UPDATE sessions SET last_activity = ?", time.Now().Add(-time.Duration(minutes)*time.Minute).Unix())
		check(t, err)
	}

	age(121)
	equal(t, "user", c.user(), "")

	age(121)
	check(t, session.Store{}.Gc(120*60))
	equal(t, "sessions", count(t, "sessions", "1 = 1"), 0)
}

func TestQueryValuesAreNotLogged(t *testing.T) {
	const secret = "a-secret-value"
	before, err := os.ReadFile(logFile)
	check(t, err)

	if _, err := facades.Orm().Query().Exec("UPDATE no_such_table SET password = ?", secret); err == nil {
		t.Fatal("the query should fail")
	}
	after, err := os.ReadFile(logFile)
	check(t, err)

	added := string(after[len(before):])
	if !strings.Contains(added, "UPDATE no_such_table") || strings.Contains(added, secret) {
		t.Fatalf("the log shows %q", added)
	}
}
