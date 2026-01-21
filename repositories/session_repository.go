package repositories

import (
	"go_demo/models"
	"gorm.io/gorm"
)

type SessionRepository struct {
	DB *gorm.DB
}

func (r *SessionRepository) Create(session *models.UserSession) error {
	return r.DB.Create(session).Error
}

func (r *SessionRepository) FindByToken(token string) (*models.UserSession, error) {
	var session models.UserSession
	if err := r.DB.Where("token = ?", token).First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *SessionRepository) DeleteByToken(token string) error {
	return r.DB.Where("token = ?", token).Delete(&models.UserSession{}).Error
}
