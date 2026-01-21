package services

import (
	"errors"
	"go_demo/models"
	"go_demo/repositories"
)

type BookingService struct {
	Repo *repositories.BookingRepository
}

// คืนแบบ join user 
func (s *BookingService) List() ([]repositories.BookingWithUser, error) {
	return s.Repo.FindAllWithUser()
}

func (s *BookingService) Create(b *models.Booking) error {
	if b.RoomID == 0 {
		return errors.New("roomId is required")
	}
	if b.UserID == 0 {
		return errors.New("userId is required")
	}
	if b.Date == "" {
		return errors.New("date is required")
	}
	if b.StartTime == "" || b.EndTime == "" {
		return errors.New("start and end are required")
	}
	if b.Status == "" {
		b.Status = "waiting"
	}

	// เช็คเวลาชนกัน
	conflict, err := s.Repo.HasConflict(b.RoomID, b.Date, b.StartTime, b.EndTime)
	if err != nil {
		return err
	}
	if conflict {
		return errors.New("ช่วงเวลานี้ไม่ว่าง มีการจองซ้ำ")
	}

	return s.Repo.Create(b)
}

func (s *BookingService) UpdateStatus(id uint, status string) (*models.Booking, error) {
	if status != "approved" && status != "waiting" && status != "canceled" {
		return nil, errors.New("Invalid status")
	}

	b, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	b.Status = status
	if err := s.Repo.Update(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BookingService) Delete(id uint) error {
	return s.Repo.Delete(id)
}
