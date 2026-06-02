package routes

import (
	"go-crud-app/config"
	"go-crud-app/internal/middleware"
	"go-crud-app/internal/modules/auth"
	"go-crud-app/internal/modules/post"
	"go-crud-app/internal/modules/user"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, cfg config.Config, authController *auth.AuthController, userController *user.UserController, postController *post.PostController) {
	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	authRoutes := api.Group("/auth")
	authRoutes.POST("/register", authController.Register)
	authRoutes.POST("/login", authController.Login)

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	protected.GET("/profile", userController.Profile)
	protected.GET("/users", userController.FindAll)
	protected.GET("/users/:id", userController.FindByID)

	protected.GET("/posts", postController.FindAll)
	protected.GET("/posts/:id", postController.FindByID)
	protected.POST("/posts", postController.Create)
	protected.PUT("/posts/:id", postController.Update)
	protected.DELETE("/posts/:id", postController.Delete)

	admin := protected.Group("")
	admin.Use(middleware.RoleMiddleware("admin"))
	admin.POST("/users", userController.Create)
	admin.PUT("/users/:id", userController.Update)
	admin.DELETE("/users/:id", userController.Delete)
}
