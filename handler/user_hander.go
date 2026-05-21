package handler

import (
	"github.com/labstack/echo/v5"
	"github.com/ue555/echo/model"
	"github.com/ue555/echo/request"
	"net/http"
)

func GetUser(c *echo.Context) error {
	req := new(request.UserRequest)
	if err := c.Bind(req); err != nil {
		return c.String(http.StatusBadRequest, "bad request")
	}

	user := model.User{
		ID:   req.ID,
		Name: "Kouji",
	}

	return c.JSON(http.StatusOK, user)

}
