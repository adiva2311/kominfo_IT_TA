package main

import (
	"kominfo_it/config"
	"kominfo_it/routes"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	// ECHO INSTANCE
	e := echo.New()

	// MIDDLEWARES
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS("*"))

	//ROUTES
	routes.APIRoutes(e)

	// VIPER CONFIG
	appConfig := config.ViperConfig()

	// ASSIGN TO VARIABLES
	api_host := appConfig.APIHost
	api_port := appConfig.APIPort

	// START SERVER
	// e.Logger.Fatal(e.Start(api_host + ":" + api_port))
	e.Start(api_host + ":" + api_port)
}
