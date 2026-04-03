package model

import "time"

// User 用户表
type User struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username   string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	Password   string    `gorm:"type:varchar(128);not null" json:"-"`
	Email      string    `gorm:"type:varchar(128);uniqueIndex" json:"email"`
	Avatar     string    `gorm:"type:varchar(256)" json:"avatar"`
	TotalSpace int64     `gorm:"not null;default:10737418240" json:"total_space"` // 10GB
	UsedSpace  int64     `gorm:"not null;default:0" json:"used_space"`
	Status     int8      `gorm:"not null;default:1" json:"status"` // 1=active 0=disabled
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (User) TableName() string { return "users" }
