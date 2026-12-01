package models

import "time"

// Activity is one mutating admin API call; Username is a snapshot so rows outlive the account.
type Activity struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement" validate:"required"`
	UserID    *uint     `json:"user_id"`
	Username  string    `json:"username" gorm:"type:varchar(16);not null" validate:"required"`
	Method    string    `json:"method" gorm:"type:varchar(8);not null" validate:"required"`
	Path      string    `json:"path" gorm:"type:varchar(255);not null" validate:"required"`
	Target    string    `json:"target" gorm:"type:varchar(64);not null;default:''" validate:"required"`
	Status    int       `json:"status" gorm:"not null" validate:"required"`
	IP        string    `json:"ip" gorm:"type:varchar(64);not null;default:''" validate:"required"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime" validate:"required"`
}
