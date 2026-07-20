-- MeGate 防火墙系统 MySQL 建表脚本
-- 适配 MySQL 5.7 (CentOS 7.9)

CREATE DATABASE IF NOT EXISTS megate DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE megate;

-- ============================================================
-- 1. 身份绑定表：MAC-IP-邮箱映射
-- ============================================================
CREATE TABLE identity_bindings (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    mac         VARCHAR(17) NOT NULL,           -- aa:bb:cc:dd:ee:ff（展示用）
    mac_bin     BINARY(6) NOT NULL,             -- 6字节原始MAC（查询用，精确匹配）
    ip          VARCHAR(45),                    -- 动态学习或静态指定
    email       VARCHAR(128) NOT NULL,
    group_name  VARCHAR(64) DEFAULT 'default',  -- 研发组、访客组等
    bind_type   ENUM('static','dynamic') DEFAULT 'static',
    verified    BOOLEAN DEFAULT FALSE,
    expire_time DATETIME,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_mac (mac),
    UNIQUE KEY uk_mac_bin (mac_bin),
    INDEX idx_email (email),
    INDEX idx_group (group_name)
);

-- ============================================================
-- 2. 端口转发规则表（必须先于 acl_rules 创建，供外键引用）
-- ============================================================
CREATE TABLE forward_rules (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(128) NOT NULL,
    ext_ip      VARCHAR(45) NOT NULL,            -- 防火墙 WAN 口 IP
    ext_port    INT NOT NULL,
    int_ip      VARCHAR(45) NOT NULL,            -- 内部服务器 IP
    int_port    INT NOT NULL,
    proto       VARCHAR(10) DEFAULT 'tcp',
    enabled     BOOLEAN DEFAULT TRUE,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_ext (ext_ip, ext_port, proto)
);

-- ============================================================
-- 3. ACL 规则表
-- ============================================================
CREATE TABLE acl_rules (
    id              INT AUTO_INCREMENT PRIMARY KEY,
    priority        INT NOT NULL DEFAULT 100,        -- 越小越优先
    name            VARCHAR(128),                    -- 规则名称/描述
    src_macs        JSON,                            -- ["aa:bb:cc:dd:ee:ff"]
    src_email_suffix VARCHAR(128),                   -- "@company.com"
    src_group       VARCHAR(64),                     -- 引用 identity_bindings.group_name
    dst_ip          VARCHAR(45),
    dst_port        INT,
    proto           VARCHAR(10) DEFAULT 'all',       -- tcp/udp/icmp/all
    action          ENUM('PERMIT','DENY','PERMIT_AND_FORWARD') NOT NULL,
    forward_rule_id INT,
    enabled         BOOLEAN DEFAULT TRUE,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (forward_rule_id) REFERENCES forward_rules(id) ON DELETE SET NULL,
    INDEX idx_priority (priority)
);

-- ============================================================
-- 4. 审计日志表
-- ============================================================
CREATE TABLE audit_logs (
    id          BIGINT AUTO_INCREMENT PRIMARY KEY,
    ts          TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    src_mac     VARCHAR(17),
    src_mac_bin BINARY(6),                        -- 便于按MAC精确查询
    src_ip      VARCHAR(45),
    src_email   VARCHAR(128),
    dst_ip      VARCHAR(45),
    dst_port    INT,
    proto       VARCHAR(10),
    action      ENUM('PERMIT','DENY') NOT NULL,
    rule_id     INT,
    detail      VARCHAR(512),                     -- 附加信息
    INDEX idx_ts (ts),
    INDEX idx_ts_action (ts, action),             -- 按时间+动作组合查询
    INDEX idx_src_mac_bin (src_mac_bin)
);

-- ============================================================
-- 5. 管理员账号表
-- ============================================================
CREATE TABLE admins (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    username    VARCHAR(64) NOT NULL UNIQUE,
    password    VARCHAR(255) NOT NULL,            -- bcrypt hash
    email       VARCHAR(128),
    role        ENUM('admin','viewer') DEFAULT 'admin',
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login  TIMESTAMP NULL
);

-- ============================================================
-- 6. 初始数据
-- ============================================================

-- 初始管理员（密码: admin123，部署后务必修改）
INSERT INTO admins (username, password, email, role)
VALUES ('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'admin@example.com', 'admin');

-- 示例数据：转发规则（必须先插入，acl_rules 通过外键引用）
INSERT INTO forward_rules (name, ext_ip, ext_port, int_ip, int_port, proto) VALUES
('Web服务', '10.0.0.1', 8080, '192.168.1.100', 80, 'tcp'),
('SSH跳板', '10.0.0.1', 2222, '192.168.1.50', 22, 'tcp');

-- 示例数据：ACL 规则
INSERT INTO acl_rules (priority, name, src_email_suffix, dst_ip, dst_port, proto, action, forward_rule_id) VALUES
(10, '研发部访问Web', '@company.com', '192.168.1.100', 80, 'tcp', 'PERMIT_AND_FORWARD', 1),
(20, '管理员SSH', '@company.com', '192.168.1.50', 22, 'tcp', 'PERMIT_AND_FORWARD', 2),
(100, '默认拒绝', NULL, NULL, NULL, 'all', 'DENY', NULL);

-- ============================================================
-- 7. 日志清理存储过程（cron 每月执行一次）
-- ============================================================
DELIMITER //
CREATE PROCEDURE cleanup_old_logs(IN retention_days INT)
BEGIN
    DELETE FROM audit_logs WHERE ts < DATE_SUB(NOW(), INTERVAL retention_days DAY) LIMIT 10000;
END //
DELIMITER ;
