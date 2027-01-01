package missionhandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/internal/transport/httpserver/middleware"
)

func Colonize(missionService MissionService) func(c *gin.Context) {
	return func(c *gin.Context) {
		userID, err := middleware.RetrieveUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Err: err.Error(),
			})

			return
		}

		var req ColonizeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Err: "invalid request body",
			})

			return
		}

		mission, err := missionService.Colonize(
			c.Request.Context(),
			models.MissionStart{
				UserID:          userID,
				PlanetFrom:      req.PlanetFrom,
				PlanetTo:        toCoordinatesModel(req.PlanetTo),
				Cargo:           toResources(req.Cargo),
				Fleet:           toFleetUnits(req.FleetUnitCount),
				SpeedMultiplier: req.SpeedMultiplier,
			},
		)
		if err != nil {
			handleColonizeError(c, err)
			return
		}

		c.JSON(http.StatusOK, fromUserMission(mission))
	}
}

func handleColonizeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrColonizePlanetAlreadyExists):
		c.JSON(http.StatusConflict, ErrorResponse{
			Err: "planet already exists at the target coordinates",
		})
	case errors.Is(err, models.ErrPlanetDoesNotBelongToUser):
		c.JSON(http.StatusForbidden, ErrorResponse{
			Err: "the planet does not belong to the user",
		})
	case errors.Is(err, models.ErrFleetCannotBeEmpty):
		c.JSON(http.StatusForbidden, ErrorResponse{
			Err: "fleet cannot be empty",
		})
	case errors.Is(err, models.ErrColonizationMaxPlanetsReached):
		c.JSON(http.StatusForbidden, ErrorResponse{
			Err: "colonization max planets reached",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Err: err.Error(),
		})
	}
}
