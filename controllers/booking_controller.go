package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go_demo/models"
	"go_demo/services"
)

type BookingController struct {
	Service *services.BookingService
}

type CreateBookingRequest struct {
	RoomID  uint   `json:"roomId" binding:"required"`
	UserID  uint   `json:"userId" binding:"required"`
	Date    string `json:"date" binding:"required"`  // YYYY-MM-DD
	Start   string `json:"start" binding:"required"` // HH:MM
	End     string `json:"end" binding:"required"`   // HH:MM
	Purpose string `json:"purpose"`                  // note
}

type UpdateBookingStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (c *BookingController) GetBookings(ctx *gin.Context) {
	items, err := c.Service.List()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, items)
}

func (c *BookingController) CreateBooking(ctx *gin.Context) {
	var req CreateBookingRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	b := &models.Booking{
		RoomID:    req.RoomID,
		UserID:    req.UserID,
		Date:      req.Date,
		StartTime: req.Start,
		EndTime:   req.End,
		Status:    "waiting",
		Note:      req.Purpose,
	}

	if err := c.Service.Create(b); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"success": true, "booking": b})
}

func (c *BookingController) UpdateBookingStatus(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid booking id"})
		return
	}

	var req UpdateBookingStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	updated, err := c.Service.UpdateStatus(uint(id64), req.Status)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, updated)
}

func (c *BookingController) DeleteBooking(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid booking id"})
		return
	}

	if err := c.Service.Delete(uint(id64)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true})
}
