package handlers

import (
	"net/http"

	"megate/internal/domain"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RulesHandler 处理 ACL 规则和转发规则的 CRUD
type RulesHandler struct {
	DB *gorm.DB
}

// ---------- ACL Rules ----------

// List 查询所有 ACL 规则
func (h *RulesHandler) List(c *gin.Context) {
	var list []domain.AclRule
	if err := h.DB.Preload("ForwardRule").Order("priority asc").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// Get 查询单条 ACL 规则
func (h *RulesHandler) Get(c *gin.Context) {
	var item domain.AclRule
	if err := h.DB.Preload("ForwardRule").First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}
	c.JSON(http.StatusOK, item)
}

// Create 创建 ACL 规则
func (h *RulesHandler) Create(c *gin.Context) {
	var item domain.AclRule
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

// Update 更新 ACL 规则
func (h *RulesHandler) Update(c *gin.Context) {
	var item domain.AclRule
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

// Delete 删除 ACL 规则
func (h *RulesHandler) Delete(c *gin.Context) {
	if err := h.DB.Delete(&domain.AclRule{}, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

// ---------- Forward Rules ----------

// ListForward 查询所有转发规则
func (h *RulesHandler) ListForward(c *gin.Context) {
	var list []domain.ForwardRule
	if err := h.DB.Order("id desc").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// CreateForward 创建转发规则
func (h *RulesHandler) CreateForward(c *gin.Context) {
	var item domain.ForwardRule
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

// UpdateForward 更新转发规则
func (h *RulesHandler) UpdateForward(c *gin.Context) {
	var item domain.ForwardRule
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

// DeleteForward 删除转发规则
func (h *RulesHandler) DeleteForward(c *gin.Context) {
	if err := h.DB.Delete(&domain.ForwardRule{}, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}
