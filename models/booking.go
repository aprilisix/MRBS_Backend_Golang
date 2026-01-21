package models

import "time"

type Booking struct {
  ID        uint      `gorm:"primaryKey" json:"id"`
  RoomID    uint      `gorm:"index;not null" json:"roomId"`
  UserID    uint      `gorm:"index;not null" json:"userId"`
  Date      string    `gorm:"type:varchar(10);index;not null" json:"date"`
  StartTime string    `gorm:"type:time;not null" json:"startTime"`
  EndTime   string    `gorm:"type:time;not null" json:"endTime"`
  Status    string    `gorm:"type:varchar(20);index;not null;default:'waiting'" json:"status"`
  Note      string    `gorm:"type:text" json:"purpose"`
  CreatedAt time.Time `json:"createdAt"`
  UpdatedAt time.Time `json:"updatedAt"`
}

