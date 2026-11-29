package userhandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/internal/transport/httpserver/middleware"
)

const (
	minLoginLength = 3
	maxLoginLength = 12
)

type UserResponse struct {
	UserID string `json:"userID"`
}

type ErrorResponse struct {
	Err string `json:"err"`
}

func CreateUser(userService UserService) func(c *gin.Context) {
	return func(c *gin.Context) {
		userID, err := middleware.RetrieveUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Err: err.Error(),
			})

			return
		}

		userLogin, err := middleware.RetrieveUserLogin(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Err: err.Error(),
			})

			return
		}

		err = userService.CreateUser(c.Request.Context(), models.User{
			ID:    userID,
			Login: userLogin,
		})
		if err != nil {
			handleServiceError(c, err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "user created",
		})
	}
}

func handleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrUserAlreadyExists):
		c.JSON(http.StatusConflict, ErrorResponse{
			Err: "user with this login already exists",
		})
	default:
		// Internal server error for unhandled cases
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Err: "internal server error",
		})
	}
}
