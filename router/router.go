package router

import (
	"main/controllers"

	"github.com/gofiber/fiber/v3"
)

func MainRouter(app *fiber.App) {
	// Main Routes
	mainGroup := app.Group("/")
	// Account Routes
	accountGroup := app.Group("/account")

	// List of Main Routes
	mainGroup.Get("/", controllers.MainRoute)
	// List of Account Routes
	accountGroup.Get("/home", controllers.AccountFind)
	accountGroup.Post("/login", controllers.AccountLogin)
	accountGroup.Post("/logout", controllers.AccountLogout)
	accountGroup.Post("/register", controllers.AccountRegister)

}
