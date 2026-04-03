package dao

import (
	"cloudpan/model"
	"cloudpan/pkg/db"

	"gorm.io/gorm"
)

type UserDAO struct{}

func NewUserDAO() *UserDAO { return &UserDAO{} }

func (d *UserDAO) db() *gorm.DB { return db.GetMySQL() }

func (d *UserDAO) Create(user *model.User) error {
	return d.db().Create(user).Error
}

func (d *UserDAO) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := d.db().Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *UserDAO) GetByID(id int64) (*model.User, error) {
	var user model.User
	err := d.db().First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *UserDAO) UpdateUsedSpace(userID int64, delta int64) error {
	return d.db().Model(&model.User{}).Where("id = ?", userID).
		UpdateColumn("used_space", gorm.Expr("used_space + ?", delta)).Error
}
