package handlers

import (
	"net/http"

	"megate/internal/domain"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GroupsHandler 处理分组的 CRUD
type GroupsHandler struct {
	DB *gorm.DB
}

// List 查询所有分组
func (h *GroupsHandler) List(c *gin.Context) {
	var list []domain.Group
	if err := h.DB.Order("id desc").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// Create 创建分组
func (h *GroupsHandler) Create(c *gin.Context) {
	var item domain.Group
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "创建失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

// Update 更新分组
func (h *GroupsHandler) Update(c *gin.Context) {
	var item domain.Group
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.DB.Save(&item).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "更新失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

// Delete 删除分组
func (h *GroupsHandler) Delete(c *gin.Context) {
	if err := h.DB.Delete(&domain.Group{}, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}
