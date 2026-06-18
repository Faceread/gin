package routes

import (
	"myblog-backend/controllers"
	"myblog-backend/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/register", controllers.Register)
		api.POST("/login", controllers.Login)

		posts := api.Group("/posts")
		{
			posts.GET("", controllers.ListPosts)
			posts.GET("/:id", controllers.GetPost)
			posts.Use(middleware.AuthRequired())
			{
				posts.POST("", controllers.CreatePost)
				posts.PUT("/:id", controllers.UpdatePost)
				posts.DELETE("/:id", controllers.DeletePost)
			}
		}

		// Comments routes - separate from posts to avoid routing conflicts
		comments := api.Group("/comments")
		{
			comments.GET("/post/:post_id", controllers.ListComments) // Public read
			comments.Use(middleware.AuthRequired())
			{
				comments.POST("/post/:post_id", controllers.CreateComment)
			}
		}
	}
}
