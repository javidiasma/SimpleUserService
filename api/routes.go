package api

import (
	"github.com/labstack/echo/v4"
	"net/http"
)

func LoadRoutes(e *echo.Echo) {
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Hello, World from Echo!")
	})

	e.POST("users", AddUser)

	e.GET("/users/:id", GetUserByID)

	e.GET("/users", GetUsersList)

	e.DELETE("/users/:id", DeleteUserByID)
}
