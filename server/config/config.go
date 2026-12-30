package config

import (
	"net/url"

	"github.com/goravel/framework/contracts/database/driver"
	"github.com/goravel/framework/contracts/route"
	contractssession "github.com/goravel/framework/contracts/session"
	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/support/path"
	ginfacades "github.com/goravel/gin/facades"
	mysqlfacades "github.com/goravel/mysql/facades"
	sqlitefacades "github.com/goravel/sqlite/facades"

	"visual-commerce/app/http/session"
	"visual-commerce/app/support"
)

// Boot registers all configuration. Env names match the Laravel app.
func Boot() {
	config := facades.Config()

	config.Add("app", map[string]any{
		"name":            env("APP_NAME", "Laravel"),
		"env":             env("APP_ENV", "production"),
		"debug":           setting("APP_DEBUG", false),
		"timezone":        "UTC",
		"locale":          env("APP_LOCALE", "en"),
		"fallback_locale": "en",
		"key":             config.Env("APP_KEY", ""),
		"url":             env("APP_URL", "http://localhost"),
	})

	config.Add("http", map[string]any{
		"default": "gin",
		"drivers": map[string]any{
			"gin": map[string]any{
				"body_limit":   21504,
				"header_limit": 64,
				"route":        func() (route.Route, error) { return ginfacades.Route("gin"), nil },
			},
		},
		"url":             env("APP_URL", "http://localhost"),
		"listen_host":     env("APP_HOST", "127.0.0.1"),
		"listen_port":     env("APP_PORT", "8000"),
		"trusted_proxies": env("TRUSTED_PROXIES", ""),
		"request_timeout": 30,
		"default_client":  "default",
		"clients":         map[string]any{"default": map[string]any{"timeout": "30s"}},
	})

	config.Add("logging", map[string]any{
		"default": "stack",
		"channels": map[string]any{
			"stack": map[string]any{"driver": "stack", "channels": []string{"single"}},
			"single": map[string]any{
				"driver": "single", "path": env("LOG_FILE", path.Storage("logs/server.log")),
				"level": env("LOG_LEVEL", "debug"), "print": true,
			},
		},
	})

	config.Add("hashing", map[string]any{
		"driver": "bcrypt",
		"bcrypt": map[string]any{"rounds": setting("BCRYPT_ROUNDS", 12)},
	})

	config.Add("auth", map[string]any{
		// Minutes a password reset link works, and seconds before another is sent.
		"reset_expire":   60,
		"reset_throttle": 60,
		// Minutes a "remember me" cookie lasts: 400 days, as in Laravel.
		"remember_lifetime": 576000,
	})

	config.Add("cache", map[string]any{
		"default": "memory",
		"stores":  map[string]any{"memory": map[string]any{"driver": "custom", "via": support.NewMemoryCache}},
		"prefix":  "visual_commerce_cache",
	})

	config.Add("database", map[string]any{
		"default": env("DB_CONNECTION", "mysql"),
		"connections": map[string]any{
			"mysql": map[string]any{
				"dsn":      mysqlDSN(),
				"database": env("DB_DATABASE", "laravel"),
				"charset":  "utf8mb4",
				"via":      func() (driver.Driver, error) { return mysqlfacades.Mysql("mysql") },
			},
			"sqlite": map[string]any{
				"dsn":      sqliteDSN(),
				"database": env("DB_DATABASE", "../database/database.sqlite"),
				"via":      func() (driver.Driver, error) { return sqlitefacades.Sqlite("sqlite") },
			},
		},
		"pool": map[string]any{
			"max_idle_conns":    setting("DB_MAX_IDLE_CONNS", 25),
			"max_open_conns":    setting("DB_MAX_OPEN_CONNS", 50),
			"conn_max_idletime": 300,
			"conn_max_lifetime": 1800,
		},
		"slow_threshold": 200,
		"migrations":     map[string]any{"table": "migrations"},
	})

	config.Add("mail", map[string]any{
		"mailer":   env("MAIL_MAILER", "log"),
		"host":     env("MAIL_HOST", "127.0.0.1"),
		"port":     setting("MAIL_PORT", 2525),
		"username": env("MAIL_USERNAME", ""),
		"password": env("MAIL_PASSWORD", ""),
		"timeout":  20, // seconds, below http.request_timeout
		"from": map[string]any{
			"address": env("MAIL_FROM_ADDRESS", "hello@example.com"),
			"name":    env("MAIL_FROM_NAME", env("APP_NAME", "Laravel")),
		},
	})

	config.Add("queue", map[string]any{
		"default":     "sync",
		"connections": map[string]any{"sync": map[string]any{"driver": "sync"}},
	})

	config.Add("session", map[string]any{
		"default": env("SESSION_DRIVER", "database"),
		"drivers": map[string]any{
			"database": map[string]any{
				"driver": "custom",
				"via":    func() (contractssession.Driver, error) { return session.Store{}, nil },
			},
		},
		"lifetime":    setting("SESSION_LIFETIME", 120),
		"gc_interval": 30,
		"cookie":      env("SESSION_COOKIE", "visual-commerce-session"),
		"path":        env("SESSION_PATH", "/"),
		"domain":      env("SESSION_DOMAIN", ""),
		"secure":      setting("SESSION_SECURE_COOKIE", config.GetString("app.env") == "production"),
		"http_only":   setting("SESSION_HTTP_ONLY", true),
		"same_site":   env("SESSION_SAME_SITE", "lax"),
	})

	config.Add("vite", map[string]any{
		"build_directory": "build",
		"hot_file":        "hot",
		"manifest":        "manifest.json",
	})

	config.Add("inertia", map[string]any{
		"ssr":             setting("INERTIA_SSR_ENABLED", true),
		"ssr_url":         env("INERTIA_SSR_URL", "http://127.0.0.1:13714") + "/render",
		"ssr_timeout_ms":  setting("INERTIA_SSR_TIMEOUT_MS", 1500),
		"ssr_concurrency": setting("INERTIA_SSR_CONCURRENCY", 32),
	})

	config.Add("media", map[string]any{
		"root": env("MEDIA_ROOT", path.Base("../storage/app/public")),
	})

	config.Add("seeder", map[string]any{
		"admin_name":     env("SUPER_ADMIN_NAME", "Super Admin"),
		"admin_email":    env("SUPER_ADMIN_EMAIL", ""),
		"admin_password": env("SUPER_ADMIN_PASSWORD", ""),
	})

	config.Add("commerce", map[string]any{
		"currency": env("COMMERCE_CURRENCY", "MYR"),
		"addons":   map[string]any{"enabled": setting("COMMERCE_ADDONS_ENABLED", false)},
		"buy_now":  map[string]any{"enabled": setting("COMMERCE_BUY_NOW_ENABLED", false)},
	})
}

// setting treats "null" and empty values as unset, as Laravel does.
func setting(key string, fallback any) any {
	value := facades.Config().Env(key, fallback)
	if value == "null" || value == "" {
		return fallback
	}

	return value
}

func env(key, fallback string) string {
	value, _ := setting(key, fallback).(string)
	return value
}

func mysqlDSN() string {
	address := "tcp(" + env("DB_HOST", "127.0.0.1") + ":" + env("DB_PORT", "3306") + ")"
	if socket := env("DB_SOCKET", ""); socket != "" {
		address = "unix(" + socket + ")"
	}

	options := url.Values{
		"charset":           {"utf8mb4"},
		"parseTime":         {"true"},
		"loc":               {"UTC"},
		"interpolateParams": {"true"},
	}

	return env("DB_USERNAME", "root") + ":" + env("DB_PASSWORD", "") + "@" + address + "/" +
		env("DB_DATABASE", "laravel") + "?" + options.Encode()
}

// sqliteDSN enforces foreign keys, as Laravel does, and lets readers continue
// while one connection writes.
func sqliteDSN() string {
	options := url.Values{
		"_pragma": {"foreign_keys(1)", "busy_timeout(10000)", "journal_mode(wal)"},
		"_txlock": {"immediate"},
	}

	return "file:" + env("DB_DATABASE", "../database/database.sqlite") + "?" + options.Encode()
}
