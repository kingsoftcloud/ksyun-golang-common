package ip

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"net"
	"net/http"
	"os"
	"strings"
)

func GetClientIP(r *http.Request) string {
	for _, h := range []string{"X-Forwarded-For", "X-Real-IP", "X-Client-Ip", "X-Cluster-Client-Ip", "X-Forwarded", "Client-Ip"} {
		addresses := strings.Split(r.Header.Get(h), ",")
		// 从右到左处理头部，直到我们得到一个非本地地址。
		// 最右边的地址是最可信的。
		for i := len(addresses) - 1; i >= 0; i-- {
			ip := strings.TrimSpace(addresses[i])
			// 验证IP是否有效且不是私有或环回地址
			realIP := net.ParseIP(ip)
			if !realIP.IsGlobalUnicast() || isPrivateAddress(realIP) {
				continue
			}
			return ip
		}
	}

	// 如果在头部中没有找到有效的IP，使用RemoteAddr
	ip, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		// 如果发生这种情况，那么这是一个错误或net.SplitHostPort()解析的错误。记录日志并继续处理请求。
		return ""
	}

	return ip
}

// 检查IP地址是否在私有范围内
func isPrivateAddress(ip net.IP) bool {
	private := false
	privateNetworks := []net.IPNet{
		{IP: net.IPv4zero, Mask: net.IPv4Mask(192, 0, 0, 0)},
		{IP: net.IPv4zero, Mask: net.IPv4Mask(172, 0, 0, 0)},
		{IP: net.IPv4zero, Mask: net.IPv4Mask(10, 0, 0, 0)},
	}
	for _, r := range privateNetworks {
		if r.Contains(ip) {
			private = true
		}
	}
	return private
}

// 获取本地 IP 地址
func GetLocalIPAddress() (string, error) {
	hostname, err := getHostname()
	if err != nil {
		return "", err
	}

	ips, err := net.LookupIP(hostname)
	if err != nil {
		return "", err
	}

	// 选择 IPv4 地址
	for _, ip := range ips {

		if ip.String() == "0.0.0.0" {
			logrus.Infof(("occur 0.0.0.0 address,please check"))
			continue
		}

		if ip.To4() != nil {
			return ip.String(), nil
		}
	}

	return "", fmt.Errorf("No IPv4 address found for %s", hostname)
}

// 获取主机名
func getHostname() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", err
	}
	return hostname, nil
}
