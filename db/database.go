package db

import (
	"github.com/mdzahid786/gin-app/config"
	"gorm.io/gorm"
)

type Database interface {
	Connect(cfg *config.Config) error
	Close() error
	GetConn() *gorm.DB
}
