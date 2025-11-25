package db

import (
	"fmt"

	"github.com/mdzahid786/gin-app/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type MysqlDatabase struct {
	conn *gorm.DB
}

func (my *MysqlDatabase) Connect(cfg *config.Config) error {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DbUser, cfg.DbPass, cfg.DbHost, cfg.DbName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to open DB: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping DB: %w", err)
	}

	my.conn = db
	return nil
}

func (my *MysqlDatabase) Close() error {
	if my.conn == nil {
		return nil
	}

	sqlDB, err := my.conn.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}

func (my *MysqlDatabase) GetConn() *gorm.DB {
	return my.conn
}
