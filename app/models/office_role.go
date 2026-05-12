package models

import "time"

type OfficeRole struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name" gorm:"column:display_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (OfficeRole) TableName() string {
	return "office_roles"
}
