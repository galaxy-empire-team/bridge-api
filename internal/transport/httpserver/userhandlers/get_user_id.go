package userhandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/internal/transport/httpserver/middleware"
)

func GetUserID(userService UserService) func(c *gin.Context) {
	return func(c *gin.Context) {
		userLogin, err := middleware.RetrieveUserLogin(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Err: err.Error(),
			})

			return
		}

		userID, err := userService.GetUserID(c.Request.Context(), userLogin)
		if err != nil {
			handleGetUserIDError(c, err)
			return
		}

		c.JSON(http.StatusOK, UserResponse{
			UserID: userID.String(),
		})
	}
}

func handleGetUserIDError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrUserNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Err: "user not found",
		})
	case errors.Is(err, models.ErrInvalidLogin):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "invalid login",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Err: "internal server error",
		})
	}
}
