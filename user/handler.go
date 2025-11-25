package user

import (
	"github.com/gin-gonic/gin"
	"github.com/mdzahid786/gin-app/middleware"
)

type Handler struct {
	Service *Service
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.POST("/api/users/login", h.Service.LoginUser)
	r.POST("/api/users/create", h.Service.CreateUser)
	r.GET("/api/users/me/:id", middleware.JwtMiddleware(), h.Service.UserInfo)
}
