package handlers

import (
	"fmt"
	"net/http"

	"megate/internal/domain"
	"megate/internal/iptables"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// FirewallHandler 处理防火墙启停控制
type FirewallHandler struct {
	DB *gorm.DB
}

// Status 获取防火墙运行状态
func (h *FirewallHandler) Status(c *gin.Context) {
	var setting domain.SystemSetting
	running := false
	if err := h.DB.Where("`key` = ?", "firewall_running").First(&setting).Error; err == nil {
		running = setting.Value == "true"
	}
	c.JSON(http.StatusOK, gin.H{"running": running})
}

// Start 启动防火墙：加载所有规则到 iptables
func (h *FirewallHandler) Start(c *gin.Context) {
	if err := h.ApplyAllRules(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "启动失败: " + err.Error()})
		return
	}
	h.setRunning(true)
	c.JSON(http.StatusOK, gin.H{"message": "防火墙已启动", "running": true})
}

// Stop 停止防火墙：清空 iptables 中本系统管理的规则
func (h *FirewallHandler) Stop(c *gin.Context) {
	_ = iptables.FlushNAT()
	_ = iptables.FlushFORWARD()
	h.setRunning(false)
	c.JSON(http.StatusOK, gin.H{"message": "防火墙已停止", "running": false})
}

// Restart 重启防火墙
func (h *FirewallHandler) Restart(c *gin.Context) {
	_ = iptables.FlushNAT()
	_ = iptables.FlushFORWARD()
	if err := h.ApplyAllRules(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重启失败: " + err.Error()})
		return
	}
	h.setRunning(true)
	c.JSON(http.StatusOK, gin.H{"message": "防火墙已重启", "running": true})
}

func (h *FirewallHandler) setRunning(running bool) {
	val := "false"
	if running {
		val = "true"
	}
	h.DB.Where("`key` = ?", "firewall_running").Assign(domain.SystemSetting{Value: val}).FirstOrCreate(&domain.SystemSetting{})
}

// ApplyAllRules 加载所有规则到 iptables（导出供启动时调用）
func (h *FirewallHandler) ApplyAllRules() error {
	var bindings []domain.IdentityBinding
	if err := h.DB.Find(&bindings).Error; err != nil {
		return fmt.Errorf("查询绑定: %w", err)
	}

	var rules []domain.AclRule
	if err := h.DB.Preload("ForwardRule").Where("enabled = ?", true).Order("priority asc").Find(&rules).Error; err != nil {
		return fmt.Errorf("查询规则: %w", err)
	}

	var fwdRules []domain.ForwardRule
	if err := h.DB.Where("enabled = ?", true).Find(&fwdRules).Error; err != nil {
		return fmt.Errorf("查询转发规则: %w", err)
	}

	// 加载分组网段
	groupNetworks := make(map[string]string)
	var groups []domain.Group
	if err := h.DB.Find(&groups).Error; err == nil {
		for _, g := range groups {
			groupNetworks[g.Name] = g.Networks
		}
	}

	// 应用 DNAT 转发规则
	for _, r := range fwdRules {
		_ = iptables.AddDNAT(r.ExtIP, r.ExtPort, r.IntIP, r.IntPort, r.Proto)
	}

	// 应用设备绑定规则
	for _, b := range bindings {
		if !b.Online {
			continue
		}
		if b.Action == "DROP" {
			_ = iptables.BlockMAC(b.MAC)
		} else {
			networks := groupNetworks[b.GroupName]
			iptables.AcceptMACByNetwork(b.MAC, networks)
		}
	}

	// 应用 ACL 规则（FORWARD 链）
	for _, r := range rules {
		srcIP := ""
		dstPort := ""
		if r.DstPort != nil {
			dstPort = fmt.Sprintf("%d", *r.DstPort)
		}
		_ = iptables.AddFORWARD(srcIP, r.DstIP, dstPort, r.Proto)
	}

	return nil
}
