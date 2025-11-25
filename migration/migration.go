package migration

import (
	"github.com/mdzahid786/gin-app/db"
	"github.com/mdzahid786/gin-app/user"
)

func Migration(database db.Database) {
	conn := database.GetConn()
	conn.AutoMigrate(&user.User{})
}
