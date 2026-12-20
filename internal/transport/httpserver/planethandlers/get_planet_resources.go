package planethandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/bridge-api/internal/models"
	"github.com/galaxy-empire-team/bridge-api/internal/transport/httpserver/middleware"
)

func GetPlanetResources(planetService PlanetService) func(c *gin.Context) {
	return func(c *gin.Context) {
		userID, err := middleware.RetrieveUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Err: err.Error(),
			})

			return
		}

		var req PlanetIDRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Err: "invalid request body",
			})

			return
		}

		resources, err := planetService.GetPlanetResources(c.Request.Context(), userID, req.PlanetID)
		if err != nil {
			handleGetPlanetResourcesError(c, err)
			return
		}

		c.JSON(http.StatusOK, PlanetResources{
			Metal:     resources.Metal,
			Crystal:   resources.Crystal,
			Gas:       resources.Gas,
			UpdatedAt: resources.UpdatedAt.UTC(),
		})
	}
}

func handleGetPlanetResourcesError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrPlanetNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Err: "planet not found",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Err: err.Error(),
		})
	}
}
