package model

import "time"

// Share 分享记录
type Share struct {
	ID         int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64      `gorm:"index;not null" json:"user_id"`
	UserFileID int64      `gorm:"not null" json:"user_file_id"`
	ShareCode  string     `gorm:"type:varchar(32);uniqueIndex;not null" json:"share_code"`
	ExtractPwd string     `gorm:"type:varchar(8)" json:"extract_pwd"`  // 提取码
	ExpireAt   *time.Time `json:"expire_at"`                           // nil=永久
	MaxViews   int        `gorm:"not null;default:0" json:"max_views"` // 0=无限
	ViewCount  int        `gorm:"not null;default:0" json:"view_count"`
	Status     int8       `gorm:"not null;default:1" json:"status"` // 1=active 0=cancelled
	CreatedAt  time.Time  `json:"created_at"`
}

func (Share) TableName() string { return "shares" }
