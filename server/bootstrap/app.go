package bootstrap

import (
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/foundation/configuration"
	frameworkfoundation "github.com/goravel/framework/foundation"

	"visual-commerce/app/console"
	"visual-commerce/app/http"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/support"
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
		WithCommands(console.Commands).
		WithRules(requests.Rules).
		WithRouting(routes.Web).
		WithCallback(support.HideQueryValues).
		WithRunners(func() []foundation.Runner { return []foundation.Runner{&http.Server{}} }).
		Create()
}
