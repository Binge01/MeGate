# MeGate CentOS 7.9 部署指南

## 1. 系统准备

```bash
# 基础依赖
yum install -y epel-release
yum install -y gcc make cmake git wget curl net-tools bridge-utils

# MySQL 5.7
yum install -y https://dev.mysql.com/get/mysql57-community-release-el7-11.noarch.rpm
yum install -y mysql-community-server mysql-community-client
systemctl enable mysqld && systemctl start mysqld

# 获取临时密码并修改
grep 'temporary password' /var/log/mysqld.log
mysql_secure_installation

# Go 1.21+ (CentOS 7 通过 SCL 安装)
yum install -y centos-release-scl
yum install -y rhel/go-toolset-1.21
echo 'source /opt/rh/go-toolset-1.21/enable' >> /etc/profile.d/go.sh
source /opt/rh/go-toolset-1.21/enable

# iptables 已随系统安装，无需额外操作
# 确认版本
iptables --version
```

## 2. 数据库初始化

```bash
mysql -u root -p < sql/schema.sql
```

## 3. 编译部署

```bash
# 编译 Go 服务
source /opt/rh/go-toolset-1.21/enable
cd /opt/megate
go build -o /usr/local/bin/firewall-engine ./cmd/engine

# 安装 WebUI
cp -r webui/dist /var/www/megate
```

## 4. iptables 规则模板

### 4.1 基础规则（/etc/sysconfig/iptables）

```bash
*filter
:INPUT DROP [0:0]
:FORWARD DROP [0:0]
:OUTPUT ACCEPT [0:0]

# 允许已建立连接
-A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
-A FORWARD -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT

# 允许回环
-A INPUT -i lo -j ACCEPT

# 允许管理端口（从内网访问）
-A INPUT -i eth1 -p tcp --dport 8080 -j ACCEPT
-A INPUT -i eth1 -p tcp --dport 80 -j ACCEPT

# 允许 Captive Portal HTTP 重定向（未绑定设备）
-A INPUT -p tcp --dport 80 -m conntrack --ctstate NEW -m limit --limit 30/min --limit-burst 50 -j ACCEPT
-A INPUT -p tcp --dport 80 -m conntrack --ctstate NEW -j DROP

# 允许 DHCP
-A INPUT -i eth1 -p udp --dport 67:68 -j ACCEPT

# 允许 ICMP
-A INPUT -p icmp --icmp-type echo-request -j ACCEPT

# 丢弃其他
-A INPUT -j DROP

# FORWARD 链：默认拒绝，由 firewall-engine 动态管理
-A FORWARD -j DROP

COMMIT

*nat
:PREROUTING ACCEPT [0:0]
:POSTROUTING ACCEPT [0:0]
:OUTPUT ACCEPT [0:0]

# SNAT：内网设备访问外网时伪装为 WAN 口 IP
-A POSTROUTING -s 192.168.1.0/24 -o eth0 -j MASQUERADE

# DNAT：端口转发规则由 firewall-engine 动态添加
# 示例：外部8080 -> 内部192.168.1.100:80
# -A PREROUTING -i eth0 -p tcp --dport 8080 -j DNAT --to-destination 192.168.1.100:80

COMMIT
```

### 4.2 加载规则

```bash
# 备份原有规则
cp /etc/sysconfig/iptables /etc/sysconfig/iptables.bak

# 加载新规则
iptables-restore < /etc/sysconfig/iptables

# 持久化（iptables-services 包）
yum install -y iptables-services
systemctl enable iptables
service iptables save
```

### 4.3 开启 IP 转发

```bash
echo "net.ipv4.ip_forward = 1" >> /etc/sysctl.conf
sysctl -p
```

## 5. systemd 服务

创建 `/etc/systemd/system/megate.service`：

```ini
[Unit]
Description=MeGate Firewall Control Plane
After=network.target mysqld.service
Requires=mysqld.service

[Service]
Type=simple
ExecStartPre=/usr/local/bin/firewall-engine --init-iptables
ExecStart=/usr/local/bin/firewall-engine \
    --db-dsn="megate:password@tcp(127.0.0.1:3306)/megate" \
    --listen=:8080 \
    --wan-interface=eth0 \
    --lan-interface=eth1
ExecStopPost=/usr/local/bin/firewall-engine --restore-iptables
Restart=always
RestartSec=5
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
```

```bash
systemctl daemon-reload
systemctl enable megate
systemctl start megate
```

## 6. nginx 反向代理

```nginx
server {
    listen 80;
    server_name firewall.local;

    location / {
        root /var/www/megate;
        try_files $uri $uri/ /index.html;
    }

    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

## 7. 日志归档 cron

```bash
# 每月 1 日凌晨 3 点清理 90 天前日志
0 3 1 * * mysql -u root -p'password' megate -e "CALL cleanup_old_logs(90);"
```

## 8. 备份策略

```bash
# 每日全量备份（保留 7 天）
0 2 * * * mysqldump -u root -p'password' megate | gzip > /var/backup/megate_$(date +\%Y\%m\%d).sql.gz
# 清理 7 天前备份
0 3 * * * find /var/backup/megate_*.sql.gz -mtime +7 -delete
```

## 9. 验证清单

```bash
# 1. 检查服务状态
systemctl status megate mysqld iptables

# 2. 检查 iptables 规则
iptables -L -n -v
iptables -t nat -L -n -v

# 3. 测试 API
curl http://localhost:8080/api/v1/rules

# 4. 测试连通性（从客户端）
# 未绑定设备应被重定向到 Captive Portal
curl -I http://10.0.0.1

# 5. 检查审计日志
mysql -u root -p megate -e "SELECT * FROM audit_logs ORDER BY ts DESC LIMIT 10;"

# 6. 检查 conntrack 表
conntrack -L | head -20
```
