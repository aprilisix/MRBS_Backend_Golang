package repositories

import (
	"go_demo/models"
	"gorm.io/gorm"
	"time"
)

type BookingRepository struct {
	DB *gorm.DB
}

type BookingWithUser struct {
	ID     uint `json:"id"`
	RoomID uint `json:"roomId"`
	UserID uint `json:"userId"`

	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`

	Date    string `json:"date"`
	Start   string `json:"start"`
	End     string `json:"end"`
	Status  string `json:"status"`
	Purpose string `json:"purpose"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Time string `json:"time"`
}

/*
	=========================
	  FIND ALL (JOIN USERS) 
=========================
*/
func (r *BookingRepository) FindAllWithUser() ([]BookingWithUser, error) {
	var items []BookingWithUser

	err := r.DB.Table("bookings").
		Select(`
			bookings.id,
			bookings.room_id,
			bookings.user_id,
			users.name  as name,
			users.email as email,
			users.phone as phone,
			bookings.date,
			bookings.start_time as start,
			bookings.end_time   as end,
			bookings.status,
			bookings.note       as purpose,
			bookings.created_at,
			bookings.updated_at
		`).
		Joins("LEFT JOIN users ON users.id = bookings.user_id").
		Order("bookings.id desc").
		Scan(&items).Error

	if err != nil {
		return nil, err
	}

	// เติม field "time" ให้ FE ที่ยังใช้รูปแบบ "HH:MM - HH:MM"
	for i := range items {
		if items[i].Start != "" && items[i].End != "" {
			items[i].Time = items[i].Start + " - " + items[i].End
		}
	}

	return items, nil
}

/*
	=========================
	  FIND ALL
=========================
*/
func (r *BookingRepository) FindAll() ([]models.Booking, error) {
	var items []models.Booking
	if err := r.DB.Order("id desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *BookingRepository) FindByID(id uint) (*models.Booking, error) {
	var b models.Booking
	if err := r.DB.First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BookingRepository) Create(b *models.Booking) error {
	return r.DB.Create(b).Error
}

func (r *BookingRepository) Update(b *models.Booking) error {
	return r.DB.Save(b).Error
}

func (r *BookingRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Booking{}, id).Error
}

/*
	=========================
	  CONFLICT CHECK 
=========================
*/
func (r *BookingRepository) HasConflict(roomID uint, date string, start string, end string) (bool, error) {
	var count int64
	err := r.DB.Model(&models.Booking{}).
		Where("room_id = ? AND date = ? AND status <> 'canceled'", roomID, date).
		Where("NOT (? <= start_time OR ? >= end_time)", end, start).
		Count(&count).Error
	return count > 0, err
}

/*
	=========================
	  EXISTS APPROVED TODAY ✅
=========================
*/
func (r *BookingRepository) ExistsApprovedOnDate(roomID uint, date string) (bool, error) {
	var count int64
	err := r.DB.Model(&models.Booking{}).
		Where("room_id = ? AND date = ? AND status = 'approved'", roomID, date).
		Count(&count).Error
	return count > 0, err
}
