package router

import (
	"github.com/labstack/echo/v5"
	"github.com/ue555/echo/handler"
)

func SetupRoutes(e *echo.Echo) {
	e.GET("/", handler.Hello)
	e.GET("/users", handler.GetUser)
}
