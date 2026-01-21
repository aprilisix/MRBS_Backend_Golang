package services

import (
	"errors"
	"go_demo/models"
	"go_demo/repositories"
	"time"
)

type RoomService struct {
	Repo        *repositories.RoomRepository
	BookingRepo *repositories.BookingRepository // optional: nil ได้
}

func (s *RoomService) ListRooms(includeInactive bool) ([]models.Room, error) {
	return s.Repo.FindAll(includeInactive)
}

func (s *RoomService) GetRoomByID(id uint) (*models.Room, error) {
	return s.Repo.FindByID(id)
}

func (s *RoomService) CreateRoom(room *models.Room) error {
	if room.Name == "" {
		return errors.New("name is required")
	}
	if room.Capacity <= 0 {
		room.Capacity = 10
	}
	if room.Status == "" {
		room.Status = "ว่าง"
	}
	// default active
	// (gorm default true) แต่กันไว้
	if !room.IsActive {
		// allow create inactive if you want; otherwise force true
	}
	if room.Image == "" {
		room.Image = "/rooms/room1.jpg"
	}
	return s.Repo.Create(room)
}

func (s *RoomService) UpdateRoom(id uint, patch *models.Room) (*models.Room, error) {
	room, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// ===== business rule: disable room check =====
	willDisable := patch.IsActive == false && room.IsActive == true
	if willDisable {
		// rule 1: status indicates using
		if room.Status == "มีการใช้งาน" {
			return nil, errors.New("ไม่สามารถปิดใช้งานห้องได้ เนื่องจากมีการใช้งานอยู่")
		}

		// rule 2: approved booking today (if BookingRepo exists)
		if s.BookingRepo != nil {
			today := time.Now().Format("2006-01-02")
			hasApproved, berr := s.BookingRepo.ExistsApprovedOnDate(room.ID, today)
			if berr != nil {
				return nil, berr
			}
			if hasApproved {
				return nil, errors.New("ไม่สามารถปิดใช้งานห้องได้ เนื่องจากมีการใช้งานอยู่")
			}
		}
	}

	// ===== apply patch (เฉพาะ field ที่ FE ใช้) =====
	if patch.Name != "" {
		room.Name = patch.Name
	}
	room.Desc = patch.Desc
	if patch.Capacity > 0 {
		room.Capacity = patch.Capacity
	}
	if patch.Image != "" {
		room.Image = patch.Image
	}
	if patch.Status != "" {
		room.Status = patch.Status
	}
	// bool ต้องอัปเดตตรงๆ
	room.IsActive = patch.IsActive

	if err := s.Repo.Update(room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *RoomService) DeleteRoom(id uint) error {
	return s.Repo.Delete(id)
}

func (s *RoomService) UpdateRoomImage(id uint, imagePath string) (*models.Room, error) {
	room, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	room.Image = imagePath
	if err := s.Repo.Update(room); err != nil {
		return nil, err
	}
	return room, nil
}
