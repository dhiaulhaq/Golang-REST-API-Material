package main

import (
	"backend-golang/controllers"
	"backend-golang/middlewares"
	"backend-golang/models"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	models.ConnectDatabase()

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello World!",
		})
	})

	api := router.Group("/api")
	{
		api.POST("/register", controllers.Register)
		api.POST("/login", controllers.Login)

		protected := api.Group("/")
		protected.Use(middlewares.AuthMiddleware())
		{
			protected.GET("/posts", controllers.FindPosts)
			protected.POST("/posts", controllers.StorePost)
			protected.GET("/posts/:id", controllers.FindPostById)
			protected.PUT("/posts/:id", controllers.UpdatePost)
			protected.DELETE("/posts/:id", controllers.DeletePost)
		}
	}

	router.Run(":3000")
}
