package user

import "time"

type User struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	Name      string `gorm:"size:100;not null"`
	Email     string `gorm:"size:150;unique;not null"`
	Password  string `gorm:"size:255;not null"`
	Age       uint   `gorm:"default:0"`
	Status    uint   `gorm:"default:1"` // 1=active, 0=inactive
	CreatedAt time.Time
	UpdatedAt time.Time
}
