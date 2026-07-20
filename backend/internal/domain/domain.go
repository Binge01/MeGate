package domain

import "time"

// SystemSetting 系统设置
type SystemSetting struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Key       string    `json:"key" gorm:"size:64;uniqueIndex"`
	Value     string    `json:"value" gorm:"size:256"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Group 分组管理
type Group struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:64;uniqueIndex"`
	Networks  string    `json:"networks" gorm:"size:1024"`
	Remark    string    `json:"remark" gorm:"size:256"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IdentityBinding MAC-用户名-邮箱绑定
type IdentityBinding struct {
	ID        int        `json:"id" gorm:"primaryKey"`
	MAC       string     `json:"mac" gorm:"size:17;uniqueIndex"`
	MACBin    []byte     `json:"-" gorm:"size:6;uniqueIndex"`
	Username  string     `json:"username" gorm:"size:64"`
	Email     string     `json:"email" gorm:"size:128;index"`
	GroupName string     `json:"group_name" gorm:"size:64;default:default;index"`
	BindType  string     `json:"bind_type" gorm:"size:10;default:static"`
	Verified  bool       `json:"verified" gorm:"default:false"`
	Online    bool       `json:"online" gorm:"default:true"`
	Action    string     `json:"action" gorm:"size:10;default:ACCEPT"`
	ExpireAt  *time.Time `json:"expire_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// ForwardRule 端口转发规则
type ForwardRule struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:128;not null"`
	ExtIP     string    `json:"ext_ip" gorm:"size:45;not null"`
	ExtPort   int       `json:"ext_port" gorm:"not null"`
	IntIP     string    `json:"int_ip" gorm:"size:45;not null"`
	IntPort   int       `json:"int_port" gorm:"not null"`
	Proto     string    `json:"proto" gorm:"size:10;default:tcp"`
	Enabled   bool      `json:"enabled" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AclRule ACL 访问控制规则
type AclRule struct {
	ID             int          `json:"id" gorm:"primaryKey"`
	Priority       int          `json:"priority" gorm:"not null;default:100;index"`
	Name           string       `json:"name" gorm:"size:128"`
	SrcMacs        string       `json:"src_macs" gorm:"type:text"`
	SrcEmailSuffix string       `json:"src_email_suffix" gorm:"size:128"`
	SrcGroup       string       `json:"src_group" gorm:"size:64"`
	DstIP          string       `json:"dst_ip" gorm:"size:45"`
	DstPort        *int         `json:"dst_port"`
	Proto          string       `json:"proto" gorm:"size:10;default:all"`
	Action         string       `json:"action" gorm:"size:30;not null"`
	ForwardRuleID  *int         `json:"forward_rule_id"`
	ForwardRule    *ForwardRule `json:"forward_rule,omitempty" gorm:"foreignKey:ForwardRuleID"`
	Enabled        bool         `json:"enabled" gorm:"default:true"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

// AuditLog 审计日志
type AuditLog struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Timestamp time.Time `json:"timestamp" gorm:"index"`
	SrcMAC    string    `json:"src_mac" gorm:"size:17"`
	SrcMACBin []byte    `json:"-" gorm:"size:6;index"`
	SrcIP     string    `json:"src_ip" gorm:"size:45"`
	SrcEmail  string    `json:"src_email" gorm:"size:128"`
	DstIP     string    `json:"dst_ip" gorm:"size:45"`
	DstPort   int       `json:"dst_port"`
	Proto     string    `json:"proto" gorm:"size:10"`
	Action    string    `json:"action" gorm:"size:10;not null"`
	RuleID    *int      `json:"rule_id"`
	Detail    string    `json:"detail" gorm:"size:512"`
}

// Admin 管理员
type Admin struct {
	ID        int        `json:"id" gorm:"primaryKey"`
	Username  string     `json:"username" gorm:"size:64;uniqueIndex"`
	Password  string     `json:"-" gorm:"size:255"`
	Email     string     `json:"email" gorm:"size:128"`
	Role      string     `json:"role" gorm:"size:10;default:admin"`
	CreatedAt time.Time  `json:"created_at"`
	LastLogin *time.Time `json:"last_login"`
}
