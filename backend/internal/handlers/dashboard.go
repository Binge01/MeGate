package handlers

import (
	"net/http"

	"megate/internal/domain"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DashboardHandler 处理仪表盘统计
type DashboardHandler struct {
	DB *gorm.DB
}

// Stats 返回系统统计数据
func (h *DashboardHandler) Stats(c *gin.Context) {
	var bindingCount int64
	h.DB.Model(&domain.IdentityBinding{}).Count(&bindingCount)

	var ruleCount int64
	h.DB.Model(&domain.AclRule{}).Count(&ruleCount)

	var forwardCount int64
	h.DB.Model(&domain.ForwardRule{}).Count(&forwardCount)

	var logCount int64
	h.DB.Model(&domain.AuditLog{}).Count(&logCount)

	var permitCount int64
	h.DB.Model(&domain.AuditLog{}).Where("action = ?", "PERMIT").Count(&permitCount)

	var denyCount int64
	h.DB.Model(&domain.AuditLog{}).Where("action = ?", "DENY").Count(&denyCount)

	var recentLogs []domain.AuditLog
	h.DB.Order("timestamp desc").Limit(10).Find(&recentLogs)

	c.JSON(http.StatusOK, gin.H{
		"binding_count": bindingCount,
		"rule_count":    ruleCount,
		"forward_count": forwardCount,
		"log_count":     logCount,
		"permit_count":  permitCount,
		"deny_count":    denyCount,
		"recent_logs":   recentLogs,
	})
}
