package repositories

import (
	"go_demo/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func (r *UserRepository) FindAll() ([]models.User, error) {
	var users []models.User
	err := r.DB.Find(&users).Error
	return users, err
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := r.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}



func (r *UserRepository) Create(user *models.User) error {
	return r.DB.Create(user).Error
}

func (r *UserRepository) Update(id uint, user *models.User) (*models.User, error) {
	var updated models.User

	if err := r.DB.Model(&updated).
		Where("id = ?", id).
		Updates(user).
		Error; err != nil {
		return nil, err
	}

	// ดึงข้อมูลล่าสุดกลับมา
	if err := r.DB.First(&updated, id).Error; err != nil {
		return nil, err
	}

	return &updated, nil
}


func (r *UserRepository) Delete(id uint) error {
	return r.DB.Delete(&models.User{}, id).Error
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
