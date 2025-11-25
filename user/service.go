package user

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mdzahid786/gin-app/utils"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	Repo *Repository
}

type UserRequest struct {
	Name     string `json:"name" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Age      int    `json:"age" binding:"required,gte=1,lte=120"`
}

type UserLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// HashPassword generates a bcrypt hash
func (s *Service) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (s *Service) CheckPasswordHash(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *Service) LoginUser(c *gin.Context) {
	var req UserLoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, utils.ErrInvalidInput, err.Error())
		return
	}

	user, err := s.Repo.GetUserByEmail(req.Email)
	if err != nil {
		utils.Error(c, http.StatusUnauthorized, utils.ErrUserNotFound, nil)
		return
	}

	if !s.CheckPasswordHash(req.Password, user.Password) {
		utils.Error(c, http.StatusUnauthorized, utils.ErrWrongPassword, nil)
		return
	}

	token, err := utils.GenerateJwtToken(int(user.ID), user.Email)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, utils.ErrTokenCreation, err.Error())
		return
	}

	utils.Success(c, gin.H{
		"user":  user,
		"token": token,
	})
}

func (s *Service) CreateUser(c *gin.Context) {
	var req UserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, utils.ErrInvalidInput, err.Error())
		return
	}

	hashedPassword, err := s.HashPassword(req.Password)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, utils.ErrHashPassword, err.Error())
		return
	}

	user := &User{
		Name:      req.Name,
		Email:     req.Email,
		Password:  hashedPassword,
		Age:       uint(req.Age),
		Status:    1,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	createdUser, err := s.Repo.Create(user)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.Success(c, gin.H{"user": createdUser})
}

func (s *Service) UserInfo(c *gin.Context) {
	param := c.Param("id")
	if param == "" {
		utils.Error(c, http.StatusBadRequest, utils.ErrInvalidInput, "missing user id")
		return
	}

	id, err := strconv.Atoi(param)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, utils.ErrInvalidInput, err.Error())
		return
	}

	// Check JWT user id
	userId, ok := c.Get("userId")
	if !ok || id != userId.(int) {
		utils.Error(c, http.StatusUnauthorized, utils.ErrUnauthorizedAccess, nil)
		return
	}

	user := User{ID: uint(id)}

	if err := s.Repo.GetUserInfo(&user); err != nil {
		utils.Error(c, http.StatusNotFound, utils.ErrUserNotFound, nil)
		return
	}

	utils.Success(c, gin.H{"user": user})
}
