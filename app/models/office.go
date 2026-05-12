package models

import "time"

type Office struct {
	ID            uint              `json:"id" gorm:"primaryKey"`
	UUID          string            `json:"uuid"`
	Name          string            `json:"name"`
	CrmID         string            `json:"crm_id" gorm:"column:crm_id"`
	ProvinceID    uint              `json:"province_id" gorm:"column:province_id"`
	DeactivatedAt *time.Time        `json:"deactivated_at" gorm:"column:deactivated_at"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Users         []*OfficeUserRole `json:"users" gorm:"foreignKey:OfficeID"`
}

func (Office) TableName() string {
	return "offices"
}
