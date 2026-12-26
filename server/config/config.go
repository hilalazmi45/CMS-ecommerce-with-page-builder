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

	"visual-commerce/app/support"
)

// Boot registers all configuration. Env names match the Laravel app.
func Boot() {
	config := facades.Config()

	config.Add("app", map[string]any{
		"name":            env("APP_NAME", "Laravel"),
		"env":             env("APP_ENV", "production"),
		"debug":           config.Env("APP_DEBUG", false),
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
				"driver": "single", "path": path.Storage("logs/server.log"),
				"level": env("LOG_LEVEL", "debug"), "print": true,
			},
		},
	})

	config.Add("hashing", map[string]any{
		"driver": "bcrypt",
		"bcrypt": map[string]any{"rounds": config.Env("BCRYPT_ROUNDS", 12)},
	})

	config.Add("cache", map[string]any{
		"default": "memory",
		"stores":  map[string]any{"memory": map[string]any{"driver": "memory"}},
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
		},
		"pool": map[string]any{
			"max_idle_conns":    config.Env("DB_MAX_IDLE_CONNS", 25),
			"max_open_conns":    config.Env("DB_MAX_OPEN_CONNS", 50),
			"conn_max_idletime": 300,
			"conn_max_lifetime": 1800,
		},
		"slow_threshold": 200,
		"migrations":     map[string]any{"table": "migrations"},
	})

	config.Add("session", map[string]any{
		"default": "database",
		"drivers": map[string]any{
			"database": map[string]any{
				"driver": "custom",
				"via":    func() (contractssession.Driver, error) { return support.NewDatabaseSession(), nil },
			},
		},
		"lifetime":    config.Env("SESSION_LIFETIME", 120),
		"gc_interval": 30,
		"cookie":      env("SESSION_COOKIE", "visual-commerce-session"),
		"path":        env("SESSION_PATH", "/"),
		"domain":      env("SESSION_DOMAIN", ""),
		"secure":      config.Env("SESSION_SECURE_COOKIE", config.GetString("app.env") == "production"),
		"http_only":   config.Env("SESSION_HTTP_ONLY", true),
		"same_site":   env("SESSION_SAME_SITE", "lax"),
	})

	config.Add("vite", map[string]any{
		"build_directory": "build",
		"hot_file":        "hot",
		"manifest":        "manifest.json",
	})

	config.Add("inertia", map[string]any{
		"ssr":             config.Env("INERTIA_SSR_ENABLED", true),
		"ssr_url":         env("INERTIA_SSR_URL", "http://127.0.0.1:13714") + "/render",
		"ssr_timeout_ms":  config.Env("INERTIA_SSR_TIMEOUT_MS", 1500),
		"ssr_concurrency": config.Env("INERTIA_SSR_CONCURRENCY", 32),
	})

	config.Add("commerce", map[string]any{
		"currency": env("COMMERCE_CURRENCY", "MYR"),
		"addons":   map[string]any{"enabled": config.Env("COMMERCE_ADDONS_ENABLED", false)},
		"buy_now":  map[string]any{"enabled": config.Env("COMMERCE_BUY_NOW_ENABLED", false)},
	})
}

// env treats the literal "null" as unset, as Laravel does.
func env(key, fallback string) string {
	value, _ := facades.Config().Env(key, fallback).(string)
	if value == "null" || value == "" {
		return fallback
	}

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
