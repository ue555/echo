package main

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/ue555/echo/router"
)

func main() {
	e := echo.New()
	e.Use(middleware.RequestLogger())

	router.SetupRoutes(e)
	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
