package handler

import (
	"github.com/labstack/echo/v5"
	"net/http"
)

func Hello(c *echo.Context) error {
	return c.String(http.StatusOK, "Hello, World!")
}
