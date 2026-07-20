package handlers

import (
	"net/http"
	"strconv"

	"megate/internal/domain"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// LogsHandler 处理审计日志查询
type LogsHandler struct {
	DB *gorm.DB
}

// List 分页查询审计日志
func (h *LogsHandler) List(c *gin.Context) {
	var list []domain.AuditLog
	query := h.DB.Order("timestamp desc")

	if mac := c.Query("src_mac"); mac != "" {
		query = query.Where("src_mac = ?", mac)
	}
	if action := c.Query("action"); action != "" {
		query = query.Where("action = ?", action)
	}
	if dst := c.Query("dst_ip"); dst != "" {
		query = query.Where("dst_ip = ?", dst)
	}

	var total int64
	if err := query.Model(&domain.AuditLog{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计失败"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	if err := query.Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"items": list,
	})
}
