package controllers

import (
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
)

type UserController struct{}

func NewUserController() *UserController {
	return &UserController{}
}

func (r *UserController) Index(ctx http.Context) http.Response {
	var users []map[string]any

	if err := facades.Orm().Query().Table("users").Get(&users); err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	// dd("users", users)
	return ctx.Response().Success().Json(http.Json{
		"users": users,
	})
}
