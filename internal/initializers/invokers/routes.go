package invokers

import (
	"github.com/gin-gonic/gin"
	"github.com/xelilovkamran/golang-restapi-template/internal/interfaces/http/handler"
)

func RegisterRoutes(router *gin.Engine, userHandler *handler.UserHandler) {
	// health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// api
	api := router.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.POST("", userHandler.Create)
			users.GET("", userHandler.List)
			users.GET("/:id", userHandler.Get)
			users.PUT("/:id", userHandler.Update)
			users.DELETE("/:id", userHandler.Delete)
		}
	}

}
