package router

import (
	"main/controllers"

	"github.com/gofiber/fiber/v3"
)

const (
	HomeRoute     = "/home"
	LoginRoute    = "/login"
	LogoutRoute   = "/logout"
	RegisterRoute = "/register"
)

func MainRouter(app *fiber.App) {

	// Main Routes
	mainGroup := app.Group("/")
	mainGroup.Get("/", controllers.MainRoute)

	// Account Routes
	accountGroup := app.Group("/account")
	accountGroup.Post(HomeRoute, controllers.AccountData)
	accountGroup.Post(LoginRoute, controllers.AccountLogin)
	accountGroup.Post(LogoutRoute, controllers.AccountLogout)
	accountGroup.Post(RegisterRoute, controllers.AccountRegister)

	// middleware for the group /account
	accountGroup.Use(func(c fiber.Ctx) error {
		return c.Next()
	})
}
