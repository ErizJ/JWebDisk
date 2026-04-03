package db

import (
	"fmt"
	"sync"

	"cloudpan/config"
	"cloudpan/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	mysqlDB   *gorm.DB
	mysqlOnce sync.Once
)

func GetMySQL() *gorm.DB {
	mysqlOnce.Do(func() {
		c := config.Get().MySQL
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
			c.User, c.Password, c.Host, c.Port, c.DBName, c.Charset)

		logLevel := logger.Warn
		if config.Get().Server.Mode == "debug" {
			logLevel = logger.Info
		}

		var err error
		mysqlDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logLevel),
		})
		if err != nil {
			panic("failed to connect mysql: " + err.Error())
		}

		// 自动建表
		mysqlDB.AutoMigrate(
			&model.User{},
			&model.UserFile{},
			&model.FilePool{},
			&model.ChunkUpload{},
			&model.Share{},
		)
	})
	return mysqlDB
}
