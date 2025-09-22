package api

import (
	"net/http"

	"github.com/esphere-tech/n_plus_one_problem/controllers"
	"github.com/esphere-tech/n_plus_one_problem/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.Use(middlewares.CORSMiddlewares())

	api := r.Group("/api/v1")
	{
		api.GET("/", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"message": "The application is healthy",
			})
		})
		api.GET("/posts", controllers.GetAuthorsAndPosts)
		api.GET("/optimized/posts", controllers.GetAuthorsAndPostsOptimized)
	}

	return r
}
