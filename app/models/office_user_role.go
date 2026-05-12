package models

import "time"

type OfficeUserRole struct {
	ID            uint        `json:"id" gorm:"primaryKey"`
	OfficeID      uint        `json:"office_id" gorm:"column:office_id"`
	UserID        uint        `json:"user_id" gorm:"column:user_id"`
	RoleID        uint        `json:"role_id" gorm:"column:role_id"`
	DeactivatedAt *time.Time  `json:"deactivated_at" gorm:"column:deactivated_at"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	Role          *OfficeRole `json:"role" gorm:"foreignKey:RoleID"`
	User          *User       `json:"user" gorm:"foreignKey:UserID"`
}

func (OfficeUserRole) TableName() string {
	return "office_user_roles"
}
