package main

import (
	"finance-tracker/config"
	"finance-tracker/db"
	"finance-tracker/handlers"
	"finance-tracker/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg:= config.Load()
	db.Connect()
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
	r.GET("/protected", middleware.RequireAuth(), func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "you should not see this",
		})
	})
	r.Run(":"+cfg.Port)
}