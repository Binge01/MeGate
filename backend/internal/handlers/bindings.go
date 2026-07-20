package handlers

import (
	"net/http"
	"regexp"
	"strings"

	"megate/internal/domain"
	"megate/internal/iptables"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var macRe = regexp.MustCompile(`^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$`)

func validMAC(mac string) bool {
	return macRe.MatchString(mac)
}

// BindingsHandler 处理设备绑定的 CRUD
type BindingsHandler struct {
	DB *gorm.DB
}

// List 查询所有绑定
func (h *BindingsHandler) List(c *gin.Context) {
	var list []domain.IdentityBinding
	if err := h.DB.Order("id desc").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// Get 查询单个绑定
func (h *BindingsHandler) Get(c *gin.Context) {
	var item domain.IdentityBinding
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}
	c.JSON(http.StatusOK, item)
}

// Create 创建绑定
func (h *BindingsHandler) Create(c *gin.Context) {
	var item domain.IdentityBinding
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item.MAC = strings.ToUpper(item.MAC)
	if !validMAC(item.MAC) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "MAC 地址格式无效，请使用 aa:bb:cc:dd:ee:ff 格式"})
		return
	}
	if err := h.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "创建失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

// Update 更新绑定
func (h *BindingsHandler) Update(c *gin.Context) {
	var item domain.IdentityBinding
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item.MAC = strings.ToUpper(item.MAC)
	if !validMAC(item.MAC) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "MAC 地址格式无效，请使用 aa:bb:cc:dd:ee:ff 格式"})
		return
	}
	if err := h.DB.Save(&item).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "更新失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

// Delete 删除绑定
func (h *BindingsHandler) Delete(c *gin.Context) {
	if err := h.DB.Delete(&domain.IdentityBinding{}, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

// Online 切换设备上下线，根据 action 和组网段决定 iptables 规则
func (h *BindingsHandler) Online(c *gin.Context) {
	var item domain.IdentityBinding
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}

	newState := !item.Online
	if err := h.DB.Model(&item).Update("online", newState).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	h.applyMACRule(item, newState)

	status := "已上线"
	if !newState {
		status = "已离线"
	}
	c.JSON(http.StatusOK, gin.H{"online": newState, "message": status})
}

// SetAction 修改设备的 iptables 动作（DROP/ACCEPT），并实时生效
func (h *BindingsHandler) SetAction(c *gin.Context) {
	var req struct {
		Action string `json:"action" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	if req.Action != "DROP" && req.Action != "ACCEPT" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "action 必须为 DROP 或 ACCEPT"})
		return
	}

	var item domain.IdentityBinding
	if err := h.DB.First(&item, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到"})
		return
	}

	if err := h.DB.Model(&item).Update("action", req.Action).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	h.applyMACRule(item, item.Online)

	c.JSON(http.StatusOK, gin.H{"action": req.Action, "message": "动作已更新"})
}

// applyMACRule 根据设备的 action 和所属分组网段应用 iptables 规则
func (h *BindingsHandler) applyMACRule(item domain.IdentityBinding, online bool) {
	iptables.RemoveMACRule(item.MAC)
	if !online {
		return
	}
	if item.Action == "DROP" {
		_ = iptables.BlockMAC(item.MAC)
		return
	}
	// ACCEPT：查找所属分组的网段
	var group domain.Group
	networks := ""
	if err := h.DB.Where("name = ?", item.GroupName).First(&group).Error; err == nil {
		networks = group.Networks
	}
	iptables.AcceptMACByNetwork(item.MAC, networks)
}
