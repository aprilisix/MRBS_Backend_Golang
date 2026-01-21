package repositories

import (
	"go_demo/models"
	"gorm.io/gorm"
)

type RoomRepository struct {
	DB *gorm.DB
}

func (r *RoomRepository) FindAll(includeInactive bool) ([]models.Room, error) {
	var rooms []models.Room
	q := r.DB.Model(&models.Room{})

	if !includeInactive {
		q = q.Where("is_active = ?", true)
	}

	if err := q.Order("id desc").Find(&rooms).Error; err != nil {
		return nil, err
	}
	return rooms, nil
}

func (r *RoomRepository) FindByID(id uint) (*models.Room, error) {
	var room models.Room
	if err := r.DB.First(&room, id).Error; err != nil {
		return nil, err
	}
	return &room, nil
}

func (r *RoomRepository) Create(room *models.Room) error {
	return r.DB.Create(room).Error
}

func (r *RoomRepository) Update(room *models.Room) error {
	return r.DB.Save(room).Error
}

func (r *RoomRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Room{}, id).Error
}
