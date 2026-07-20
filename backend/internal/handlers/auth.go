package handlers

import (
	"fmt"
	"net/http"
	"time"

	"megate/internal/config"
	"megate/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthHandler 处理登录与用户信息
type AuthHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

// Login 用户登录，返回 JWT
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var admin domain.Admin
	if err := h.DB.Where("username = ?", req.Username).First(&admin).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	now := time.Now()
	h.DB.Model(&admin).Update("last_login", &now)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"admin_id": admin.ID,
		"username": admin.Username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenStr, err := token.SignedString([]byte(h.Cfg.JWTSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("签名失败: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":    tokenStr,
		"username": admin.Username,
		"role":     admin.Role,
	})
}

// Profile 获取当前登录用户信息
func (h *AuthHandler) Profile(c *gin.Context) {
	id, _ := c.Get("admin_id")
	var admin domain.Admin
	h.DB.First(&admin, id)
	c.JSON(http.StatusOK, gin.H{
		"username": admin.Username,
		"email":    admin.Email,
		"role":     admin.Role,
	})
}
