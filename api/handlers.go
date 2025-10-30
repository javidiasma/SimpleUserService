package api

import (
	"AvaAirportProject/database"
	"AvaAirportProject/model"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
)

func AddUser(c echo.Context) error {
	var user model.User
	if err := c.Bind(&user); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, struct {
			Error string `json:"error"`
		}{
			Error: "Invalid request payload",
		})
	}

	if user.Username == "" {
		return echo.NewHTTPError(http.StatusBadRequest, struct {
			Error string `json:"error"`
		}{
			Error: "name is required",
		})
	}
	existedUser, _ := database.GetUserByUsername(user.Username)

	if existedUser != nil {
		return c.JSON(http.StatusConflict, struct {
			Error string `json:"error"`
		}{
			Error: "this username already exists.",
		})
	}

	if user.Phone != "" {
		existedPhoneNumber, _ := database.GetUserByPhoneNumber(user.Phone)
		if existedPhoneNumber != nil {
			return c.JSON(http.StatusConflict, struct {
				Error string `json:"error"`
			}{
				Error: "this phone number already exists.",
			})
		}
	}

	userID, err := database.CreateUser(user)
	user.ID = userID
	if err != nil {
		return c.JSON(http.StatusInternalServerError, struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}{
			Error:   err.Error(),
			Message: "Could not create user",
		})
	}

	return c.JSON(http.StatusCreated, struct {
		ID       int64  `json:"id"`
		Username string `json:"name"`
		Phone    string `json:"phone"`
		Message  string `json:"message"`
	}{
		ID:       user.ID,
		Username: user.Username,
		Phone:    user.Phone,
		Message:  "User created successfully",
	})
}

func GetUsersList(c echo.Context) error {
	users, err := database.GetUsersList()
	if err != nil {
		return c.JSON(http.StatusNotFound, struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, users)
}

func GetUserByID(c echo.Context) error {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}{
			Error:   err.Error(),
			Message: "Invalid user ID",
		})
	}

	user, err := database.GetUserByID(userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, struct {
			Error string `json:"error"`
		}{
			Error: "user not found",
		})
	}

	return c.JSON(http.StatusOK, user)
}

func DeleteUserByID(c echo.Context) error {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}{
			Error:   err.Error(),
			Message: "Invalid user ID",
		})
	}

	err = database.DeleteUserByID(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, struct {
		Message string `json:"message"`
	}{
		Message: "User deleted successfully",
	})
}
