package routes

import (
	contracthttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/support"

	"goravel/app/facades"
	"goravel/app/http/controllers"
)

func Web() {
	facades.Route().Get("/", func(ctx contracthttp.Context) contracthttp.Response {
		return ctx.Response().View().Make("welcome.tmpl", map[string]any{
			"version": support.Version,
		})
	})

	facades.Route().Static("public", "./public")

	userController := controllers.NewUserController()
	facades.Route().Get("/users", userController.Index)

	gqlController := controllers.NewGraphQLController()
	facades.Route().Options("/graphql", gqlController.Serve)
	facades.Route().Post("/graphql", gqlController.Serve)
	facades.Route().Get("/graphql", gqlController.Playground)
	facades.Route().Get("/voyager", gqlController.Voyager)
}
