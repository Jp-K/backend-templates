package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	ID       uint   `gorm:"primaryKey"`
	Email    string `gorm:"uniqueIndex;not null"`
	FullName string `gorm:"column:full_name"`
}

func (User) TableName() string {
	return "users"
}
