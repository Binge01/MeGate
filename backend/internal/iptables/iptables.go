package iptables

import (
	"fmt"
	"os/exec"
	"strings"
)

// Exec 执行 iptables 命令
func Exec(args ...string) (string, error) {
	fmt.Printf("Executing iptables command: iptables %s\n", strings.Join(args, " "))
	cmd := exec.Command("iptables", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("iptables %s: %s: %w", strings.Join(args, " "), string(out), err)
	}
	return string(out), nil
}

// AddDNAT 添加 DNAT 端口转发规则
func AddDNAT(wanIP string, extPort int, intIP string, intPort int, proto string) error {
	_, err := Exec("-t", "nat", "-A", "PREROUTING",
		"-d", wanIP,
		"-p", proto,
		"--dport", fmt.Sprintf("%d", extPort),
		"-j", "DNAT",
		"--to-destination", fmt.Sprintf("%s:%d", intIP, intPort),
	)
	return err
}

// DelDNAT 删除 DNAT 端口转发规则
func DelDNAT(wanIP string, extPort int, intIP string, intPort int, proto string) error {
	_, err := Exec("-t", "nat", "-D", "PREROUTING",
		"-d", wanIP,
		"-p", proto,
		"--dport", fmt.Sprintf("%d", extPort),
		"-j", "DNAT",
		"--to-destination", fmt.Sprintf("%s:%d", intIP, intPort),
	)
	return err
}

// AddFORWARD 添加 FORWARD 放行规则
func AddFORWARD(srcIP, dstIP, dstPort, proto string) error {
	args := []string{"-A", "FORWARD"}
	if srcIP != "" {
		args = append(args, "-s", srcIP)
	}
	if proto != "" && proto != "all" {
		args = append(args, "-p", proto)
	}
	if dstIP != "" {
		args = append(args, "-d", dstIP)
	}
	if dstPort != "" {
		args = append(args, "--dport", dstPort)
	}
	args = append(args, "-j", "ACCEPT")
	_, err := Exec(args...)
	return err
}

// DelFORWARD 删除 FORWARD 放行规则
func DelFORWARD(srcIP, dstIP, dstPort, proto string) error {
	args := []string{"-D", "FORWARD"}
	if srcIP != "" {
		args = append(args, "-s", srcIP)
	}
	if proto != "" && proto != "all" {
		args = append(args, "-p", proto)
	}
	if dstIP != "" {
		args = append(args, "-d", dstIP)
	}
	if dstPort != "" {
		args = append(args, "--dport", dstPort)
	}
	args = append(args, "-j", "ACCEPT")
	_, err := Exec(args...)
	return err
}

// ListRules 列出 filter 表规则
func ListRules() (string, error) {
	return Exec("-L", "-n", "-v", "--line-numbers")
}

// ListNAT 列出 nat 表规则
func ListNAT() (string, error) {
	return Exec("-t", "nat", "-L", "-n", "-v", "--line-numbers")
}

// FlushFORWARD 清空 FORWARD 链规则
func FlushFORWARD() error {
	_, err := Exec("-F", "FORWARD")
	return err
}

// FlushNAT 清空 nat 表 PREROUTING 链规则
func FlushNAT() error {
	_, err := Exec("-t", "nat", "-F", "PREROUTING")
	return err
}

// removeRulesByChain 移除指定链中匹配 MAC 的所有规则
func removeRulesByChain(mac, chain string) {
	output, err := Exec("-S", chain)
	if err != nil {
		return
	}
	macLower := strings.ToLower(mac)
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if !strings.HasPrefix(line, "-A ") {
			continue
		}
		if !strings.Contains(strings.ToLower(line), macLower) {
			continue
		}
		delLine := "-D" + line[2:]
		args := strings.Fields(delLine)
		Exec(args...)
	}
}

// BlockMAC 通过 MAC 地址在 FORWARD 和 INPUT 链中 DROP 该设备所有流量
func BlockMAC(mac string) error {
	RemoveMACRule(mac)
	_, err1 := Exec("-I", "FORWARD", "-m", "mac", "--mac-source", mac, "-j", "DROP")
	_, err2 := Exec("-I", "INPUT", "-m", "mac", "--mac-source", mac, "-j", "DROP")
	if err1 != nil {
		return err1
	}
	return err2
}

// AcceptMACByNetwork 按 MAC + 目标网段放行 FORWARD 和 INPUT，支持多个网段（逗号分隔）
func AcceptMACByNetwork(mac string, networks string) {
	RemoveMACRule(mac)
	if networks == "" {
		_, _ = Exec("-I", "FORWARD", "-m", "mac", "--mac-source", mac, "-j", "ACCEPT")
		_, _ = Exec("-I", "INPUT", "-m", "mac", "--mac-source", mac, "-j", "ACCEPT")
		return
	}
	for _, cidr := range strings.Split(networks, ",") {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}
		_, _ = Exec("-I", "FORWARD", "-m", "mac", "--mac-source", mac, "-d", cidr, "-j", "ACCEPT")
		_, _ = Exec("-I", "INPUT", "-m", "mac", "--mac-source", mac, "-d", cidr, "-j", "ACCEPT")
	}
}

// RemoveMACRule 移除 MAC 地址的所有自定义 FORWARD 和 INPUT 规则
func RemoveMACRule(mac string) {
	removeRulesByChain(mac, "FORWARD")
	removeRulesByChain(mac, "INPUT")
}

// FlushINPUT 清空 INPUT 链规则
func FlushINPUT() error {
	_, err := Exec("-F", "INPUT")
	return err
}
