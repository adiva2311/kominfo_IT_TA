package routes

import (
	"kominfo_it/config"
	"kominfo_it/controllers"
	"kominfo_it/middlewares"
	"log"
	"net/http"

	"github.com/labstack/echo/v5"
)

func APIRoutes(e *echo.Echo) {
	// INIT Database
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("Failed Connect to Database", err)
	}

	g := e.Group("/api")

	g.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "This is Kasir API",
		})
	})

	// HEALTH CHECK
	g.GET("/health-check", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "API is running",
		})
	})

	// User Routes
	UserController := controllers.NewUserController(db)
	g.POST("/register", UserController.Register)
	g.POST("/login", UserController.Login)

	// Data Routes
	DataController := controllers.NewDataController(db)
	g.POST("/data", DataController.CreateData, middlewares.JWTMiddleware)
	g.PUT("/data/:id", DataController.UpdateData, middlewares.JWTMiddleware)
	g.GET("/data", DataController.GetAllData, middlewares.JWTMiddleware)
	g.DELETE("/data/:id", DataController.DeleteData, middlewares.JWTMiddleware)
}
