package model

import (
	"time"

	"gorm.io/gorm"
)

// UserFile 用户文件表（虚拟文件系统）
type UserFile struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64          `gorm:"index;not null" json:"user_id"`
	ParentID  int64          `gorm:"index;not null;default:0" json:"parent_id"` // 0=根目录
	FileID    int64          `gorm:"index" json:"file_id"`                      // 关联file_pool, 文件夹为0
	Name      string         `gorm:"type:varchar(256);not null" json:"name"`
	IsDir     bool           `gorm:"not null;default:false" json:"is_dir"`
	Size      int64          `gorm:"not null;default:0" json:"size"`
	Path      string         `gorm:"type:varchar(1024)" json:"path"` // 完整路径 /a/b/c
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // 软删除=回收站
}

func (UserFile) TableName() string { return "user_files" }

// FilePool 文件池（去重存储，秒传核心）
type FilePool struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Hash      string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"hash"` // MD5
	Size      int64     `gorm:"not null" json:"size"`
	MimeType  string    `gorm:"type:varchar(128)" json:"mime_type"`
	ObjectKey string    `gorm:"type:varchar(512);not null" json:"object_key"` // MinIO key
	RefCount  int       `gorm:"not null;default:1" json:"ref_count"`         // 引用计数
	CreatedAt time.Time `json:"created_at"`
}

func (FilePool) TableName() string { return "file_pool" }

// ChunkUpload 分片上传记录
type ChunkUpload struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UploadID   string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"upload_id"`
	UserID     int64     `gorm:"index;not null" json:"user_id"`
	FileHash   string    `gorm:"type:varchar(64);not null" json:"file_hash"`
	FileName   string    `gorm:"type:varchar(256);not null" json:"file_name"`
	FileSize   int64     `gorm:"not null" json:"file_size"`
	ChunkSize  int64     `gorm:"not null" json:"chunk_size"`
	ChunkCount int       `gorm:"not null" json:"chunk_count"`
	ParentID   int64     `gorm:"not null;default:0" json:"parent_id"`
	Status     int8      `gorm:"not null;default:0" json:"status"` // 0=uploading 1=merging 2=done
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (ChunkUpload) TableName() string { return "chunk_uploads" }
