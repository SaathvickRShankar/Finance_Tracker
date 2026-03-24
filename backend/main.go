package main

import (
	"finance-tracker/config"
	"finance-tracker/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg:= config.Load()
	r := gin.Default()

	r.GET("/health",handlers.HealthCheck)
	api:= r.Group("/api")
	{
		api.GET("/test",func(ctx *gin.Context) {
			ctx.JSON(200,gin.H{
				"message":"API working",
			})
		})
	}
	r.Run(":"+cfg.Port)
}