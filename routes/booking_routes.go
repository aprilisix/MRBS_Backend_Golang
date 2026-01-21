package routes

import (
	"go_demo/controllers"
	"go_demo/repositories"
	"go_demo/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterBookingRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	bookingRepo := &repositories.BookingRepository{DB: db}
	bookingService := &services.BookingService{Repo: bookingRepo}
	controller := &controllers.BookingController{Service: bookingService}

	rg.GET("/bookings", controller.GetBookings)
	rg.POST("/bookings", controller.CreateBooking)
	rg.PUT("/bookings/:id", controller.UpdateBookingStatus)
	rg.DELETE("/bookings/:id", controller.DeleteBooking)
}
