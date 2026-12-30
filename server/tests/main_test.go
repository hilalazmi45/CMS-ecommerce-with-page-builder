// Package tests sends real HTTP requests through the complete application. It
// uses a temporary SQLite database, or MySQL when TEST_DB_PORT is set.
package tests

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/database/seeder"
	"github.com/goravel/framework/facades"
	frameworkmail "github.com/goravel/framework/mail"

	apphttp "visual-commerce/app/http"
	"visual-commerce/app/mail"
	"visual-commerce/bootstrap"
	"visual-commerce/database/seeders"
)

const appURL = "http://shop.test"

var (
	handler   http.Handler
	logFile   string
	mediaRoot string
)

func TestMain(m *testing.M) { os.Exit(run(m)) }

func run(m *testing.M) int {
	directory, err := os.MkdirTemp("", "visual-commerce")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(directory) }()

	// In tests the framework reads this path from the folder with go.mod.
	server, err := filepath.Abs("..")
	if err != nil {
		panic(err)
	}
	if logFile, err = filepath.Rel(server, filepath.Join(directory, "server.log")); err != nil {
		panic(err)
	}

	mediaRoot = filepath.Join(directory, "media")

	env := map[string]string{
		"LOG_FILE": logFile, "MEDIA_ROOT": mediaRoot,
		"APP_ENV": "testing", "APP_DEBUG": "false", "APP_NAME": "Test Shop", "APP_URL": appURL,
		"APP_KEY": strings.Repeat("k", 32), "BCRYPT_ROUNDS": "4", "INERTIA_SSR_ENABLED": "false",
		"MAIL_MAILER": "smtp", "LOG_LEVEL": "debug", "TRUSTED_PROXIES": "null",
		"SESSION_DRIVER": "database", "SESSION_DOMAIN": "null", "SESSION_SECURE_COOKIE": "false",
		"DB_CONNECTION": "sqlite", "DB_DATABASE": filepath.Join(directory, "test.sqlite"),
		// "null" is needed: an empty value would let DB_SOCKET from .env win.
		"DB_SOCKET": "null",
	}
	if port := os.Getenv("TEST_DB_PORT"); port != "" {
		env["DB_CONNECTION"], env["DB_HOST"], env["DB_PORT"] = "mysql", "127.0.0.1", port
		env["DB_DATABASE"] = os.Getenv("TEST_DB_DATABASE")
		env["DB_USERNAME"], env["DB_PASSWORD"] = "root", "null"
		if !strings.HasSuffix(env["DB_DATABASE"], "_test") {
			panic("TEST_DB_DATABASE must end in _test, because the tests delete every row")
		}
	}
	for name, value := range env {
		if err := os.Setenv(name, value); err != nil {
			panic(err)
		}
	}

	bootstrap.Boot()
	if name := facades.Orm().DatabaseName(); name != env["DB_DATABASE"] {
		panic("connected to " + name + " instead of the test database")
	}
	if err := facades.Artisan().Call("migrate"); err != nil {
		panic(err)
	}
	if handler, err = apphttp.Handler(); err != nil {
		panic(err)
	}
	logFile = filepath.Join(directory, "server.log")
	mail.Deliver = record

	return m.Run()
}

var sent []*frameworkmail.Email

func record(_, _ string, email *frameworkmail.Email) error {
	sent = append(sent, email)
	return nil
}

// fresh empties the database and creates the roles and permissions.
func fresh(t *testing.T) {
	t.Helper()

	facades.Cache().Flush()
	sent = nil

	sqlite := facades.Config().GetString("database.default") == "sqlite"
	tables, off, on := "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'", "PRAGMA defer_foreign_keys = ON", ""
	if !sqlite {
		tables = "SELECT table_name AS name FROM information_schema.tables WHERE table_schema = DATABASE()"
		off, on = "SET FOREIGN_KEY_CHECKS = 0", "SET FOREIGN_KEY_CHECKS = 1"
	}
	err := facades.Orm().Transaction(func(tx orm.Query) error {
		var names []struct{ Name string }
		if err := tx.Raw(tables).Scan(&names); err != nil {
			return err
		}
		statements := []string{off}
		for _, table := range names {
			if table.Name != "migrations" {
				statements = append(statements, "DELETE FROM "+table.Name)
			}
		}
		if on != "" {
			statements = append(statements, on)
		}
		for _, statement := range statements {
			if _, err := tx.Exec(statement); err != nil {
				return fmt.Errorf("%s: %w", statement, err)
			}
		}

		return nil
	})
	check(t, err)
	check(t, facades.Seeder().Call([]seeder.Seeder{seeders.Permissions{}, seeders.Roles{}}))
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func equal[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v; want %v", what, got, want)
	}
}

func count(t *testing.T, table, where string, values ...any) int64 {
	t.Helper()
	var total int64
	check(t, facades.Orm().Query().Raw("SELECT COUNT(*) FROM "+table+" WHERE "+where, values...).Scan(&total))

	return total
}
