package routes

import (
	"go_demo/controllers"
	"go_demo/repositories"
	"go_demo/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoomRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	roomRepo := &repositories.RoomRepository{DB: db}
	bookingRepo := &repositories.BookingRepository{DB: db}

	roomService := &services.RoomService{
		Repo:        roomRepo,
		BookingRepo: bookingRepo,
	}

	controller := &controllers.RoomController{Service: roomService}

	{
		rg.POST("/rooms/:id/image", controller.UploadRoomImage)

		rg.GET("/rooms", controller.GetRooms)
		rg.GET("/rooms/:id", controller.GetRoomByID)
		rg.POST("/rooms", controller.CreateRoom)
		rg.PUT("/rooms/:id", controller.UpdateRoom)
		rg.DELETE("/rooms/:id", controller.DeleteRoom)
	}
}
