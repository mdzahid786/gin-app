package user

import (
	"github.com/mdzahid786/gin-app/db"
	"gorm.io/gorm"
)

type Repository struct {
	DB   db.Database
	conn *gorm.DB
}

func (r *Repository) GetConn() {
	r.conn = r.DB.GetConn()
}

func (r *Repository) Create(u *User) (*User, error) {
	//conn := r.DB.GetConn()
	err := r.conn.Create(u).Error
	if err != nil {
		return u, err
	}
	return u, nil
}

func (r *Repository) GetUserByEmail(email string) (*User, error) {
	//conn := r.DB.GetConn()
	user := &User{}
	err := r.conn.Where("email = ?", email).First(user).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *Repository) GetUserInfo(user *User) error {
	//conn := r.DB.GetConn()
	err := r.conn.Find(user).Error
	if err != nil {
		return err
	}
	return nil
}
