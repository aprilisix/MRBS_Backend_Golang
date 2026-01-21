package routes

import (
	"github.com/gin-gonic/gin"
	"go_demo/controllers"
	"go_demo/middlewares"
	"go_demo/repositories"
	"go_demo/services"
	"gorm.io/gorm"
)

func RegisterUserRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	// ===== repositories =====
	userRepo := &repositories.UserRepository{DB: db}
	sessionRepo := &repositories.SessionRepository{DB: db}

	// ===== services =====
	userService := &services.UserService{
		Repo:        userRepo,
		SessionRepo: sessionRepo,
	}

	// ===== controller =====
	controller := &controllers.UserController{
		Service: userService,
	}

	rg.POST("/login", controller.Login)

	auth := rg.Group("")
	auth.Use(middlewares.AuthMiddleware(sessionRepo))
	{
		auth.POST("/logout", controller.Logout)

		auth.GET("/users", controller.GetUsers)
		auth.GET("/users/:id", controller.GetUserByID)
		auth.POST("/users", controller.CreateUser)
		auth.PUT("/users/:id", controller.UpdateUser)
		auth.DELETE("/users/:id", controller.DeleteUser)
	}
}
