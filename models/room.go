package models

import "time"

type Room struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Desc      string    `gorm:"type:text" json:"desc"`
	Capacity  int       `gorm:"not null;default:10" json:"capacity"`
	Image     string    `gorm:"type:text" json:"image"`
	Status    string    `gorm:"type:varchar(50);default:'ว่าง'" json:"status"`
	IsActive  bool      `gorm:"not null;default:true" json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
