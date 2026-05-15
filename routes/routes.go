package routes

import (
	"backend-assignment/handlers"
	"backend-assignment/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	r.POST("/signup", handlers.Signup)
	r.POST("/login", handlers.Login)

	protected := r.Group("/")

	protected.Use(middleware.AuthMiddleware())

	protected.GET("/profile", handlers.Profile)
	protected.GET("/users", handlers.GetUsers)
}
