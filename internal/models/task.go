package models

import (
	"gorm.io/gorm"
	"time"
)

type TaskStatus int

const (
	Created    TaskStatus = 0
	InProgress TaskStatus = 1
	Done       TaskStatus = 2
	Failed     TaskStatus = 3
)

// Основная модель задачи
type Task struct {
	gorm.Model
	Title       string     `gorm:"type:varchar(100);not null"`
	Description string     `gorm:"type:text"`
	LocalDate   time.Time  `gorm:"not null"`
	Status      TaskStatus `gorm:"default:0"`
	UserID      uint       `gorm:"not null"`

	Files []File `gorm:"foreignKey:TaskID"`
}

// Модель файла (картинка, PDF и т.д.)
type File struct {
	gorm.Model
	FileName string `gorm:"type:varchar(255);not null"`
	FileURL  string `gorm:"type:text;not null"`
	FileType string `gorm:"type:varchar(50)"`
	TaskID   uint   `gorm:"not null"`
}
