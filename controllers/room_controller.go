package controllers

import (
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go_demo/models"
	"go_demo/services"
)

type RoomController struct {
	Service *services.RoomService
}

func (c *RoomController) GetRooms(ctx *gin.Context) {
	includeInactive := ctx.Query("all") == "1"

	rooms, err := c.Service.ListRooms(includeInactive)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, rooms)
}

func (c *RoomController) GetRoomByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid room id"})
		return
	}

	room, err := c.Service.GetRoomByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"message": "Room not found"})
		return
	}
	ctx.JSON(http.StatusOK, room)
}

/*
CreateRoom รองรับ 2 แบบ:
1) application/json
2) multipart/form-data
   - data: JSON string
   - file: image file
*/
func (c *RoomController) CreateRoom(ctx *gin.Context) {
	ctype := ctx.GetHeader("Content-Type")
	isMultipart := strings.Contains(strings.ToLower(ctype), "multipart/form-data")

	var room models.Room

	// ===== multipart =====
	if isMultipart {
		raw := ctx.PostForm("data")
		if raw == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"message": "missing data field"})
			return
		}

		if err := json.Unmarshal([]byte(raw), &room); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid data json"})
			return
		}

		// 1) create room first (to get room.ID)
		if err := c.Service.CreateRoom(&room); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}

		// 2) upload image optional
		file, ferr := ctx.FormFile("file")
		if ferr == nil && file != nil {
			imagePath, err := saveRoomImage(ctx, room.ID, file)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}

			updatedRoom, err := c.Service.UpdateRoomImage(room.ID, imagePath)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}

			ctx.JSON(http.StatusCreated, updatedRoom)
			return
		}

		// no file -> return created room
		ctx.JSON(http.StatusCreated, room)
		return
	}

	// ===== JSON (เดิม) =====
	if err := ctx.ShouldBindJSON(&room); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if err := c.Service.CreateRoom(&room); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, room)
}

func (c *RoomController) UpdateRoom(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid room id"})
		return
	}
	id := uint(id64)

	var patch models.Room

	ctype := ctx.GetHeader("Content-Type")
	isMultipart := strings.Contains(strings.ToLower(ctype), "multipart/form-data")

	// ===== 1) parse patch =====
	if isMultipart {
		// form-data: field "data" is JSON string
		raw := ctx.PostForm("data")
		if raw != "" {
			if err := json.Unmarshal([]byte(raw), &patch); err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid data json"})
				return
			}
		} else {
			// ถ้าไม่ได้ส่ง data มาเลย ให้ถือว่าไม่มี patch
			// (ยังอัปโหลดรูปอย่างเดียวได้)
			patch = models.Room{}
		}
	} else {
		// application/json
		if err := ctx.ShouldBindJSON(&patch); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
			return
		}
	}

	// ===== 2) update room data =====
	updatedRoom, err := c.Service.UpdateRoom(id, &patch)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// ===== 3) upload image (optional) =====
	if isMultipart {
		file, ferr := ctx.FormFile("file") //key ต้องชื่อ file
		if ferr == nil && file != nil {
			imagePath, err := saveRoomImage(ctx, id, file)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}

			// ✅ UpdateRoomImage คืน 2 ค่า ต้องรับให้ถูก
			updatedRoom, err = c.Service.UpdateRoomImage(id, imagePath)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
				return
			}
		}
	}

	ctx.JSON(http.StatusOK, updatedRoom)
}

func (c *RoomController) DeleteRoom(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid room id"})
		return
	}

	if err := c.Service.DeleteRoom(uint(id)); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true})
}

func (c *RoomController) UploadRoomImage(ctx *gin.Context) {
	// parse room id
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid room id"})
		return
	}

	// รับไฟล์จาก form field ชื่อ "file"
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "missing file (field name must be 'file')"})
		return
	}

	// basic validate mime/ext
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "file must have extension"})
		return
	}
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowed[ext] {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "only .jpg, .jpeg, .png, .webp are allowed"})
		return
	}

	// สร้างโฟลเดอร์เก็บไฟล์
	if err := os.MkdirAll("./uploads/rooms", 0755); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create upload dir"})
		return
	}

	// ตั้งชื่อไฟล์ไม่ให้ชนกัน
	filename := "room_" + strconv.FormatUint(id, 10) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10) + ext
	dst := filepath.Join("./uploads/rooms", filename)

	if err := ctx.SaveUploadedFile(file, dst); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to save file"})
		return
	}

	// อัปเดต image path ลง DB
	publicPath := "/uploads/rooms/" + filename
	updated, err := c.Service.UpdateRoomImage(uint(id), publicPath)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"image":   publicPath,
		"room":    updated,
	})
}

func saveRoomImage(ctx *gin.Context, roomID uint, file *multipart.FileHeader) (string, error) {
	if err := os.MkdirAll("./uploads/rooms", 0755); err != nil {
		return "", err
	}

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("room_%d_%d%s", roomID, time.Now().UnixNano(), ext)
	dst := filepath.Join("./uploads/rooms", filename)

	if err := ctx.SaveUploadedFile(file, dst); err != nil {
		return "", err
	}

	return "/uploads/rooms/" + filename, nil
}
