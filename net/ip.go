package net

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"strings"
)

import (
	perrors "github.com/pkg/errors"
)

//IpRange - a structure that holds the start and end of a range of ip addresses
type IpRange struct {
	start net.IP
	end   net.IP
}

type IpLongRange struct {
	Start     net.IP
	End       net.IP
	StartLong string
	EndLong   string
}

// private ip range
var privateRanges = []IpRange{
	{
		start: net.ParseIP("10.0.0.0").To4(),
		end:   net.ParseIP("10.255.255.255").To4(),
	},
	{
		start: net.ParseIP("172.16.0.0").To4(),
		end:   net.ParseIP("172.31.255.255").To4(),
	},
	{
		start: net.ParseIP("192.168.0.0").To4(),
		end:   net.ParseIP("192.168.255.255").To4(),
	},
}

// InRange checks whether a given ip address is within a range given
func InRange(r IpRange, ip net.IP) bool {
	return bytes.Compare(ip, r.start) >= 0 && bytes.Compare(ip, r.end) <= 0
}

// ParseIPv4 parse IP addr from string to net.IP
//
// Params:
//     - s: IP addr in string, e.g., "1.2.3.4"
//
// Returns:
//     IP addr in net.IP
func ParseIPv4(s string) net.IP {
	ip := net.ParseIP(s)

	if ip != nil {
		ip = ip.To4()
	}

	return ip
}

// IPv4ToUint32 convert net.IP to uint32
//
// e.g., 1.2.3.4 to 0x01020304
//
// Params:
//     - ipBytes: IPv4 addr in net.IP
//
// Returns:
//     IPv4 addr in uint32
func IPv4ToUint32(ipBytes net.IP) (uint32, error) {
	if len(ipBytes) != 4 {
		return 0, fmt.Errorf("ip bytes len: %d", len(ipBytes))
	}

	var ipNum uint32
	var tmp uint32

	for i, b := range ipBytes {
		tmp = uint32(b)
		ipNum |= (tmp << uint((3-i)*8))
	}

	return ipNum, nil
}

// IPv4StrToUint32 convert IPv4 string to uint32
//
// e.g., "1.2.3.4" to 0x01020304
//
// Params:
//     - ipStr: IPv4 addr in string
//
// Returns:
//     IPv4 addr in uint32
func IPv4StrToUint32(ipStr string) (uint32, error) {
	ip := ParseIPv4(ipStr)
	if ip == nil {
		return 0, fmt.Errorf("invalid IPv4 addr string: %s", ipStr)
	}

	return IPv4ToUint32(ip)
}

// Uint32ToIPv4 convert uint32 net.IP
//
// e.g., 0x01020304 to 1.2.3.4
//
// Params:
//     - ipNum: IPv4 addr in uint32
//
// Returns:
//     IPv4 addr in net.IP
func Uint32ToIPv4(ipNum uint32) net.IP {
	var ipBytes [4]byte

	for i := 0; i < 4; i++ {
		ipBytes[3-i] = byte(ipNum & 0xFF)
		ipNum >>= 8
	}

	return net.IPv4(ipBytes[0], ipBytes[1], ipBytes[2], ipBytes[3]).To4()
}

// Uint32ToIPv4Str convert uint32 to str
//
// e.g., 0x01020304 to "1.2.3.4"
//
// Params:
//     - ipNum: IPv4 addr in uint32
//
// Returns:
//     IPv4 addr in string
func Uint32ToIPv4Str(ipNum uint32) string {
	str := fmt.Sprintf("%d.%d.%d.%d", byte(ipNum>>24), byte(ipNum>>16), byte(ipNum>>8), byte(ipNum))

	return str
}

// IsIPv4Address Check input is ipv4 address or not.
//
// param:
//     - input: a string
// return:
//     bool
func IsIPv4Address(input string) bool {
	return net.ParseIP(input).To4() != nil
}

// IsPrivateIp Check to see if an ip is in a private subnet.
//
// param:
//     - input: an ip string
// return:
//     bool
func IsPrivateIp(input string) bool {
	if ip := net.ParseIP(input).To4(); ip != nil {
		for _, r := range privateRanges {
			if InRange(r, ip) {
				return true
			}
		}
	}
	return false
}

// GetLocalIP get local ip
func GetLocalIP() (string, error) {
	faces, err := net.Interfaces()
	if err != nil {
		return "", perrors.WithStack(err)
	}

	var addr net.IP
	for _, face := range faces {
		if !isValidNetworkInterface(face) {
			continue
		}

		addrs, err := face.Addrs()
		if err != nil {
			return "", perrors.WithStack(err)
		}

		if ipv4, ok := getValidIPv4(addrs); ok {
			addr = ipv4
			if IsPrivateIp(ipv4.String()) {
				return ipv4.String(), nil
			}
		}
	}

	if addr == nil {
		return "", perrors.Errorf("can not get local IP")
	}

	return addr.String(), nil
}

func isValidNetworkInterface(face net.Interface) bool {
	if face.Flags&net.FlagUp == 0 {
		// interface down
		return false
	}

	if face.Flags&net.FlagLoopback != 0 {
		// loopback interface
		return false
	}

	if strings.Contains(strings.ToLower(face.Name), "docker") {
		return false
	}

	return true
}

func getValidIPv4(addrs []net.Addr) (net.IP, bool) {
	for _, addr := range addrs {
		var ip net.IP

		switch v := addr.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}

		if ip == nil || ip.IsLoopback() {
			continue
		}

		ip = ip.To4()
		if ip == nil {
			// not an valid ipv4 address
			continue
		}

		return ip, true
	}
	return nil, false
}

func isValidPort(port string) bool {
	if len(port) == 0 {
		return false
	}

	portInt, err := strconv.Atoi(port)
	return err == nil && portInt > 0 && portInt < 65536
}

// ParseIpMask 根据ip和子网掩码 返回IP, IPNet
func ParseIpMask(s, mask string) (net.IP, *net.IPNet, error) {
	if strings.Contains(s, "/") {
		return net.ParseCIDR(s)
	}
	ip := net.ParseIP(s)
	if ip == nil {
		return nil, nil, errors.New("IP地址错误")
	}
	maskSlice := strings.Split(mask, ".")
	if len(maskSlice) == 1 {
		s1 := fmt.Sprintf("%s/%s", s, maskSlice[0])
		return net.ParseCIDR(s1)
	}
	if len(maskSlice) < 4 {
		return nil, nil, errors.New("IP子网掩码错误")
	}

	ipMask := make(net.IPMask, net.IPv4len)
	for k, str := range maskSlice {
		b, _ := strconv.Atoi(str)
		ipMask[k] = byte(b)
	}
	mIp := ip.Mask(ipMask)
	if mIp == nil {
		return nil, nil, errors.New("IP子网掩码格式错误")
	}

	ipNet := &net.IPNet{
		IP:   mIp,
		Mask: ipMask,
	}
	return ip, ipNet, nil
}

func LastIp(n *net.IPNet) (net.IP, error) {
	if n.IP.To4() == nil {
		return net.IP{}, errors.New("does not support IPv6 addresses")
	}
	ip := make(net.IP, len(n.IP.To4()))
	binary.BigEndian.PutUint32(ip, binary.BigEndian.Uint32(n.IP.To4())|^binary.BigEndian.Uint32(net.IP(n.Mask).To4()))
	return ip, nil
}

func ParseIpLongRange(n *net.IPNet) (IpLongRange, error) {
	ipLongRange := IpLongRange{}
	startLong, err := IPv4ToUint32(n.IP)
	if err != nil {
		return ipLongRange, err
	}
	lastIp, err := LastIp(n)
	if err != nil {
		return IpLongRange{}, err
	}
	endLong, err := IPv4ToUint32(lastIp)
	if err != nil {
		return IpLongRange{}, err
	}

	return IpLongRange{
		Start:     n.IP,
		End:       lastIp,
		StartLong: fmt.Sprintf("%d", startLong),
		EndLong:   fmt.Sprintf("%d", endLong),
	}, nil
}

func ParseIpv6LongRange(n *net.IPNet) (IpLongRange, error) {
	startIP := n.IP
	endIP := make(net.IP, len(startIP))
	copy(endIP, startIP)
	// 计算结束地址
	for i := 15; i >= 0; i-- {
		endIP[i] |= ^n.Mask[i]
	}

	return IpLongRange{
		Start:     startIP,
		End:       endIP,
		StartLong: fmt.Sprintf("%s", Ipv6ToLong(startIP.String())),
		EndLong:   fmt.Sprintf("%s", Ipv6ToLong(endIP.String())),
	}, nil
}

func ParseIpMaskToInt(mask string) int {
	tmpMask := net.IPMask(net.ParseIP(mask).To4())
	bitCount, _ := tmpMask.Size()
	return bitCount
}

func Ipv6ToLong(ipv6 string) *big.Int {
	ip := net.ParseIP(ipv6)
	if ip == nil {
		return nil
	}
	ip = ip.To16()
	if ip == nil {
		return nil
	}
	return new(big.Int).SetBytes(ip)
}

func Ip() {
	_, ipNet, _ := net.ParseCIDR("2408:877E:33:42::/60")
	startIP := ipNet.IP
	endIP := make(net.IP, len(startIP))
	copy(endIP, startIP)
	// 计算结束地址
	for i := 15; i >= 0; i-- {
		endIP[i] |= ^ipNet.Mask[i]
	}
}
