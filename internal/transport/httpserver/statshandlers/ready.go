package statshandlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Ready(statsService StatsService) func(c *gin.Context) {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, StatsResponse{
			Status: statsService.Ready(),
		})
	}
}
