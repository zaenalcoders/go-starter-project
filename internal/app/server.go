package app

import (
	"net/http"

	"go-crud-app/config"
	"go-crud-app/internal/mail"
	"go-crud-app/internal/middleware"
	"go-crud-app/internal/modules/auth"
	"go-crud-app/internal/modules/post"
	"go-crud-app/internal/modules/user"
	"go-crud-app/internal/queue"
	"go-crud-app/internal/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewServer(cfg config.Config, db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLogger(), cors.Default())
	r.MaxMultipartMemory = int64(cfg.MaxUploadMB) << 20
	r.StaticFS(cfg.StoragePublicURL, http.Dir(cfg.StoragePublicPath))

	queueClient := queue.NewClient(cfg)
	mailer := mail.NewMailer(cfg)
	_ = mailer

	userRepo := user.NewUserRepository(db)
	userService := user.NewUserService(userRepo, queueClient)
	userController := user.NewUserController(userService)

	postRepo := post.NewPostRepository(db)
	postService := post.NewPostService(postRepo, cfg)
	postController := post.NewPostController(postService)

	authService := auth.NewAuthService(userRepo, cfg)
	authController := auth.NewAuthController(authService, userService)

	routes.RegisterRoutes(r, cfg, authController, userController, postController)
	return r
}
