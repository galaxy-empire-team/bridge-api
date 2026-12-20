package onboardinghandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/internal/transport/httpserver/middleware"
)

func Upgrade(onboardingService OnboardingService) func(c *gin.Context) {
	return func(c *gin.Context) {
		userID, err := middleware.RetrieveUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Err: err.Error(),
			})

			return
		}

		var req CurrentOnboardingRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Err: "invalid request body",
			})

			return
		}

		current, err := onboardingService.Upgrade(c.Request.Context(), userID, req.PlanetID)
		if err != nil {
			handleUpgradeError(c, err)
			return
		}

		c.JSON(http.StatusOK, toCurrentOnboardingResponse(current))
	}
}

func handleUpgradeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrPlanetDoesNotBelongToUser):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "planet does not belong to user",
		})
	case errors.Is(err, models.ErrOnboardingTasksNotCompleted):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "tasks not completed",
		})
	case errors.Is(err, models.ErrOnboardingStageMaxLevelReached):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "max level reached",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Err: err.Error(),
		})
	}
}
