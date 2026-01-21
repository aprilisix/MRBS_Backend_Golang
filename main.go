package main

import (
	"go_demo/config"
	"go_demo/models"
	"go_demo/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	db := config.ConnectDatabase()

	// AutoMigrate
	db.AutoMigrate(
		&models.User{},
		&models.UserSession{},
		&models.Room{},
		&models.Booking{},
	)

	r := gin.Default()
	r.Static("/uploads", "./uploads")


	api := r.Group("/api")
	routes.RegisterUserRoutes(api, db)
	routes.RegisterRoomRoutes(api, db)
	routes.RegisterBookingRoutes(api, db)

	r.Run(":8080")
}
