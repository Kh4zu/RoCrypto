package routes

import (
	"candle-backend/services"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	r.GET("/ws", func(c *gin.Context) {
		services.HandleWS(c.Writer, c.Request)
	})
}
