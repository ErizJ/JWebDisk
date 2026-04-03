package dao

import (
	"cloudpan/model"
	"cloudpan/pkg/db"

	"gorm.io/gorm"
)

type ShareDAO struct{}

func NewShareDAO() *ShareDAO { return &ShareDAO{} }

func (d *ShareDAO) db() *gorm.DB { return db.GetMySQL() }

func (d *ShareDAO) Create(s *model.Share) error {
	return d.db().Create(s).Error
}

func (d *ShareDAO) GetByCode(code string) (*model.Share, error) {
	var s model.Share
	err := d.db().Where("share_code = ? AND status = 1", code).First(&s).Error
	return &s, err
}

func (d *ShareDAO) IncrViewCount(id int64) error {
	return d.db().Model(&model.Share{}).Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

func (d *ShareDAO) Cancel(id, userID int64) error {
	return d.db().Model(&model.Share{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("status", 0).Error
}

func (d *ShareDAO) ListByUser(userID int64) ([]model.Share, error) {
	var shares []model.Share
	err := d.db().Where("user_id = ? AND status = 1", userID).
		Order("created_at DESC").Find(&shares).Error
	return shares, err
}
