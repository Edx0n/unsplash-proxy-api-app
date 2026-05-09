package main

import (
	"net/http"
	"os"

	"github.com/Edx0n/unsplash-proxy-api-app/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/api/images", handlers.ListImages)
	e.GET("/api/images/:id", handlers.GetImage)
	e.POST("/api/images", handlers.CreateImage)
	e.PUT("/api/images/:id", handlers.UpdateImage)
	e.DELETE("/api/images/:id", handlers.DeleteImage)
	e.GET("/api/stats", handlers.GetStats)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}