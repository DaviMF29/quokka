package main

import (
	"context"
	"log"
	"time"

	"quokka/internal/config"
	"quokka/internal/database"
	"quokka/internal/handler"
	"quokka/internal/middleware"
	"quokka/internal/repository"
	"quokka/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	gin.SetMode(cfg.Server.GinMode)

	mongoDB, err := database.NewMongoDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoDB.Close()

	firebaseStorage, err := database.NewFirebaseStorage(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Firebase Storage: %v", err)
	}

	userRepo := repository.NewUserRepository(mongoDB.Database)
	postRepo := repository.NewPostRepository(mongoDB.Database)
	commentRepo := repository.NewCommentRepository(mongoDB.Database)
	notificationRepo := repository.NewNotificationRepository(mongoDB.Database)
	storageRepo := repository.NewStorageRepository(firebaseStorage)

	jwtService := middleware.NewJWTService(cfg)

	authService := service.NewAuthService(userRepo, jwtService)
	userService := service.NewUserService(userRepo)
	postService := service.NewPostService(postRepo, userRepo, storageRepo, cfg)
	commentService := service.NewCommentService(commentRepo, postRepo, userRepo)
	notificationService := service.NewNotificationService(notificationRepo, userRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	postHandler := handler.NewPostHandler(postService)
	commentHandler := handler.NewCommentHandler(commentService)
	notificationHandler := handler.NewNotificationHandler(notificationService)

	router := gin.Default()

	router.Use(middleware.CORSMiddleware())

	api := router.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		posts := api.Group("/posts")
		{
			posts.GET("", postHandler.GetAll)
			posts.GET("/limited", postHandler.GetAllPaginated)
			posts.GET("/:id", postHandler.GetByID)
		}

		users := api.Group("/users")
		{
			users.GET("", userHandler.GetAll)
			users.GET("/:id", userHandler.GetByID)
			users.GET("/username/:username", userHandler.GetByUsername)
			users.GET("/:userId/posts", postHandler.GetByUserID)
		}

		comments := api.Group("/comments")
		{
			comments.GET("/post/:postId", commentHandler.GetByPostID)
		}
	}

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(jwtService))
	{
		users := protected.Group("/users")
		{
			users.PUT("/:id", userHandler.Update)
			users.DELETE("/:id", userHandler.Delete)
			users.POST("/:id/follow", userHandler.Follow)
			users.POST("/:id/unfollow", userHandler.Unfollow)
		}

		posts := protected.Group("/posts")
		{
			posts.POST("", postHandler.Create)
			posts.PUT("/:id", postHandler.Update)
			posts.DELETE("/:id", postHandler.Delete)
			posts.POST("/:id/like", postHandler.LikePost)
			posts.POST("/:id/unlike", postHandler.UnlikePost)
		}

		comments := protected.Group("/comments")
		{
			comments.POST("", commentHandler.Create)
			comments.DELETE("/:id", commentHandler.Delete)
		}

		notifications := protected.Group("/notifications")
		{
			notifications.POST("", notificationHandler.Create)
			notifications.GET("/user/:userId", notificationHandler.GetByUserID)
			notifications.PUT("/:id/read", notificationHandler.MarkAsRead)
			notifications.DELETE("/:id", notificationHandler.Delete)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	log.Printf("Starting server on port %s...", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func gracefulShutdown(mongoDB *database.MongoDB) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := mongoDB.Client.Disconnect(ctx); err != nil {
		log.Printf("Error disconnecting from MongoDB: %v", err)
	}
}
