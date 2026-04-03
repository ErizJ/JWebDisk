package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math/big"
	"time"

	"cloudpan/dao"
	"cloudpan/model"
	"cloudpan/pkg/db"

	"gorm.io/gorm"
)

type ShareService struct {
	shareDAO *dao.ShareDAO
	fileDAO  *dao.FileDAO
}

func NewShareService() *ShareService {
	return &ShareService{
		shareDAO: dao.NewShareDAO(),
		fileDAO:  dao.NewFileDAO(),
	}
}

type CreateShareReq struct {
	UserFileID int64 `json:"user_file_id" binding:"required"`
	ExpireDays int   `json:"expire_days"` // 0=永久, 1/7/30
	MaxViews   int   `json:"max_views"`   // 0=无限
	HasPwd     bool  `json:"has_pwd"`
}

type ShareInfo struct {
	ShareCode  string     `json:"share_code"`
	ExtractPwd string     `json:"extract_pwd,omitempty"`
	ExpireAt   *time.Time `json:"expire_at"`
	ShareURL   string     `json:"share_url"`
}

func (s *ShareService) CreateShare(userID int64, req *CreateShareReq) (*ShareInfo, error) {
	// 验证文件归属
	_, err := s.fileDAO.GetUserFile(req.UserFileID, userID)
	if err != nil {
		return nil, errors.New("文件不存在")
	}

	// 生成分享码
	codeBytes := make([]byte, 8)
	rand.Read(codeBytes)
	shareCode := hex.EncodeToString(codeBytes)

	// 生成提取码
	var extractPwd string
	if req.HasPwd {
		extractPwd = generatePwd(4)
	}

	// 过期时间
	var expireAt *time.Time
	if req.ExpireDays > 0 {
		t := time.Now().AddDate(0, 0, req.ExpireDays)
		expireAt = &t
	}

	share := &model.Share{
		UserID:     userID,
		UserFileID: req.UserFileID,
		ShareCode:  shareCode,
		ExtractPwd: extractPwd,
		ExpireAt:   expireAt,
		MaxViews:   req.MaxViews,
	}
	if err := s.shareDAO.Create(share); err != nil {
		return nil, err
	}

	return &ShareInfo{
		ShareCode:  shareCode,
		ExtractPwd: extractPwd,
		ExpireAt:   expireAt,
		ShareURL:   "/s/" + shareCode,
	}, nil
}

type AccessShareReq struct {
	ShareCode  string `json:"share_code" binding:"required"`
	ExtractPwd string `json:"extract_pwd"`
}

type ShareDetail struct {
	FileName string     `json:"file_name"`
	FileSize int64      `json:"file_size"`
	IsDir    bool       `json:"is_dir"`
	ShareBy  string     `json:"share_by"`
	ExpireAt *time.Time `json:"expire_at"`
}

func (s *ShareService) AccessShare(req *AccessShareReq) (*ShareDetail, int64, error) {
	share, err := s.shareDAO.GetByCode(req.ShareCode)
	if err != nil {
		return nil, 0, errors.New("分享不存在或已取消")
	}

	// 检查过期
	if share.ExpireAt != nil && share.ExpireAt.Before(time.Now()) {
		return nil, 0, errors.New("分享已过期")
	}

	// 检查提取码
	if share.ExtractPwd != "" && share.ExtractPwd != req.ExtractPwd {
		return nil, 0, errors.New("提取码错误")
	}

	// M5 — 原子性增加访问计数，同时检查 max_views
	// UPDATE shares SET view_count=view_count+1 WHERE id=? AND (max_views=0 OR view_count<max_views)
	result := db.GetMySQL().Model(&model.Share{}).
		Where("id = ? AND (max_views = 0 OR view_count < max_views)", share.ID).
		UpdateColumn("view_count", gorm.Expr("view_count + 1"))
	if result.Error != nil {
		return nil, 0, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, 0, errors.New("分享已达到最大访问次数")
	}

	// 获取文件信息
	var uf model.UserFile
	db.GetMySQL().Unscoped().First(&uf, share.UserFileID)

	var user model.User
	db.GetMySQL().First(&user, share.UserID)

	return &ShareDetail{
		FileName: uf.Name,
		FileSize: uf.Size,
		IsDir:    uf.IsDir,
		ShareBy:  user.Username,
		ExpireAt: share.ExpireAt,
	}, uf.FileID, nil
}

func (s *ShareService) CancelShare(userID, shareID int64) error {
	return s.shareDAO.Cancel(shareID, userID)
}

func (s *ShareService) ListMyShares(userID int64) ([]model.Share, error) {
	return s.shareDAO.ListByUser(userID)
}

func generatePwd(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	pwd := make([]byte, length)
	for i := range pwd {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		pwd[i] = chars[n.Int64()]
	}
	return string(pwd)
}
