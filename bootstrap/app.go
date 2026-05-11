package bootstrap

import (
	stdhttp "net/http"

	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/foundation/configuration"
	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/foundation"

	appdebug "goravel/app/support/debug"
	"goravel/config"
	"goravel/routes"
)

func Boot() contractsfoundation.Application {
	return foundation.Setup().
		WithMigrations(Migrations).
		WithMiddleware(func(middleware configuration.Middleware) {
			defaultRecover := middleware.GetRecover()

			middleware.Recover(func(ctx contractshttp.Context, err any) {
				if dumpHTML, ok := appdebug.ExtractHTML(err); ok {
					response := ctx.Response().
						Header("Content-Type", "text/html; charset=utf-8").
						String(stdhttp.StatusInternalServerError, "%s", dumpHTML)
					_ = response.Abort()
					return
				}

				if defaultRecover != nil {
					defaultRecover(ctx, err)
					return
				}

				response := ctx.Response().String(stdhttp.StatusInternalServerError, "Internal Server Error")
				_ = response.Abort()
			})
		}).
		WithRouting(func() {
			routes.Web()
			routes.Grpc()
		}).
		WithProviders(Providers).
		WithConfig(config.Boot).
		Create()
}
