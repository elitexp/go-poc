package models

import (
	"time"
)

type User struct {
	ID              uint              `json:"id" gorm:"primaryKey"`
	Name            string            `json:"name"`
	Email           string            `json:"email"`
	EmailVerifiedAt *time.Time        `json:"email_verified_at" gorm:"column:email_verified_at"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
	Offices         []*Office         `json:"offices" gorm:"many2many:user_offices;"`
	OfficeUserRoles []*OfficeUserRole `json:"officeUserRoles" gorm:"foreignKey:UserID"`
}
