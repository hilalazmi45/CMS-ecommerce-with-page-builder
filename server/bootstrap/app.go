package bootstrap

import (
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/foundation/configuration"
	frameworkfoundation "github.com/goravel/framework/foundation"

	"visual-commerce/app/http"
	"visual-commerce/config"
	"visual-commerce/database/migrations"
	"visual-commerce/database/seeders"
	"visual-commerce/routes"
)

func Boot() foundation.Application {
	return frameworkfoundation.Setup().
		WithPaths(func(paths configuration.Paths) {
			paths.Public("../public")
		}).
		WithProviders(Providers).
		WithConfig(config.Boot).
		WithMigrations(migrations.All).
		WithSeeders(seeders.All).
		WithRouting(routes.Web).
		WithRunners(func() []foundation.Runner { return []foundation.Runner{&http.Server{}} }).
		Create()
}
