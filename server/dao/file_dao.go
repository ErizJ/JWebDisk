package dao

import (
	"cloudpan/model"
	"cloudpan/pkg/db"

	"gorm.io/gorm"
)

type FileDAO struct{}

func NewFileDAO() *FileDAO { return &FileDAO{} }

func (d *FileDAO) db() *gorm.DB { return db.GetMySQL() }

// ========== UserFile ==========

func (d *FileDAO) CreateUserFile(f *model.UserFile) error {
	return d.db().Create(f).Error
}

func (d *FileDAO) GetUserFile(id, userID int64) (*model.UserFile, error) {
	var f model.UserFile
	err := d.db().Where("id = ? AND user_id = ?", id, userID).First(&f).Error
	return &f, err
}

func (d *FileDAO) ListByParent(userID, parentID int64) ([]model.UserFile, error) {
	var files []model.UserFile
	err := d.db().Where("user_id = ? AND parent_id = ?", userID, parentID).
		Order("is_dir DESC, name ASC").Find(&files).Error
	return files, err
}

func (d *FileDAO) Rename(id, userID int64, name string) error {
	return d.db().Model(&model.UserFile{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("name", name).Error
}

func (d *FileDAO) UpdatePath(id, userID int64, path string) error {
	return d.db().Model(&model.UserFile{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("path", path).Error
}

func (d *FileDAO) Move(id, userID, newParentID int64, newPath string) error {
	return d.db().Model(&model.UserFile{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]interface{}{"parent_id": newParentID, "path": newPath}).Error
}

func (d *FileDAO) SoftDelete(id, userID int64) error {
	return d.db().Where("id = ? AND user_id = ?", id, userID).Delete(&model.UserFile{}).Error
}

func (d *FileDAO) CheckNameExists(userID, parentID int64, name string) (bool, error) {
	var count int64
	err := d.db().Model(&model.UserFile{}).
		Where("user_id = ? AND parent_id = ? AND name = ?", userID, parentID, name).
		Count(&count).Error
	return count > 0, err
}

// ========== FilePool ==========

func (d *FileDAO) GetFilePoolByHash(hash string) (*model.FilePool, error) {
	var f model.FilePool
	err := d.db().Where("hash = ?", hash).First(&f).Error
	return &f, err
}

func (d *FileDAO) CreateFilePool(f *model.FilePool) error {
	return d.db().Create(f).Error
}

func (d *FileDAO) IncrRefCount(id int64) error {
	return d.db().Model(&model.FilePool{}).Where("id = ?", id).
		UpdateColumn("ref_count", gorm.Expr("ref_count + 1")).Error
}

func (d *FileDAO) DecrRefCount(id int64) error {
	return d.db().Model(&model.FilePool{}).Where("id = ?", id).
		UpdateColumn("ref_count", gorm.Expr("ref_count - 1")).Error
}

// ========== ChunkUpload ==========

func (d *FileDAO) CreateChunkUpload(c *model.ChunkUpload) error {
	return d.db().Create(c).Error
}

func (d *FileDAO) GetChunkUpload(uploadID string) (*model.ChunkUpload, error) {
	var c model.ChunkUpload
	err := d.db().Where("upload_id = ?", uploadID).First(&c).Error
	return &c, err
}

func (d *FileDAO) UpdateChunkStatus(uploadID string, status int8) error {
	return d.db().Model(&model.ChunkUpload{}).
		Where("upload_id = ?", uploadID).Update("status", status).Error
}
