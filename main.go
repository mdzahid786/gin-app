package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/mdzahid786/gin-app/config"
	"github.com/mdzahid786/gin-app/db"
	"github.com/mdzahid786/gin-app/migration"
	"github.com/mdzahid786/gin-app/user"
)

func main() {
	// 1. Config setup
	cfg := config.MustLoad()

	// 2. DB setup
	DbObj := &db.MysqlDatabase{}
	if err := DbObj.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	// 3. Migration setup
	migration.Migration(DbObj)

	// 4. Routes setup
	r := gin.Default()
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "success"})
	})

	// User Module
	userRepo := &user.Repository{DB: DbObj}
	userRepo.GetConn()
	userService := &user.Service{Repo: userRepo}
	userHandler := &user.Handler{Service: userService}
	userHandler.RegisterRoutes(r)

	// 5. Server setup
	r.Run(cfg.HTTPHost)
}
