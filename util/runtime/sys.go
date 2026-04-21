package runtime

import (
	"encoding"
	"hash/crc32"
	"math/big"
	"net"
	"os"
	"os/user"
	"runtime"

	_ "github.com/shirou/gopsutil/v3/process"
	"github.com/tv42/base58"
)

// CurrentPID returns the process id of the caller.
var CurrentPID = os.Getpid()

var (
	// delString is used as a suffix for string index tricks. This is a string which equals the ASCII
	// DEL character and is the highest possible value (in terms of codepoint, which is also
	// how redis sorts strings) for an ASCII character.
	delString = string([]byte{byte(127)})
	// nullString is used as a suffix for string index tricks. This is a string which equals the ASCII
	// NULL character and is the lowest possible value (in terms of codepoint, which is also
	// how redis sorts strings) for an ASCII character.
	nullString = string([]byte{byte(0)})
	// hardwareID is a unique id for the current machine. Right now it uses the crc32 checksum of the MAC address.
	hardwareID = ""
)

func getHardwareID() string {
	if hardwareID != "" {
		return hardwareID
	}
	address := ""
	inters, err := net.Interfaces()
	if err == nil {
		for _, inter := range inters {
			if inter.HardwareAddr.String() != "" {
				address = inter.HardwareAddr.String()
				break
			}
		}
	}
	if address == "" {
		address = "0"
	}
	check32 := crc32.ChecksumIEEE([]byte(address))
	id58 := base58.EncodeBig(nil, big.NewInt(int64(check32)))
	hardwareID = string(id58)
	return hardwareID
}

// GetFQDN returns a FQDN if it's possible, otherwise falls back to hostname.
func GetFQDN() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "unknown", err
	}

	ips, err := net.LookupIP(hostname)
	if err != nil {
		// Return the system hostname if we can't look up the IP address.
		return hostname, nil
	}

	lookup := func(ipStr encoding.TextMarshaler) (string, error) {
		ip, err := ipStr.MarshalText()
		if err != nil {
			return "", err
		}
		hosts, err := net.LookupAddr(string(ip))
		if err != nil || len(hosts) == 0 {
			return "", err
		}
		return hosts[0], nil
	}

	for _, addr := range ips {
		if ip := addr.To4(); ip != nil {
			if fqdn, err := lookup(ip); err == nil {
				return fqdn, nil
			}
		}

		if ip := addr.To16(); ip != nil {
			if fqdn, err := lookup(ip); err == nil {
				return fqdn, nil
			}
		}
	}
	return hostname, nil
}

// CurrentUsername returns the username of the current user.
func CurrentUsername() string {
	username := os.Getenv("USER")
	if len(username) > 0 {
		return username
	}

	username = os.Getenv("USERNAME")
	if len(username) > 0 {
		return username
	}

	if user, err := user.Current(); err == nil {
		username = user.Username
	}
	return username
}

func userHomeDir() string {
	if runtime.GOOS == "windows" {
		home := os.Getenv("HOMEDRIVE") + os.Getenv("HOMEPATH")
		if home == "" {
			home = os.Getenv("USERPROFILE")
		}
		return home
	}
	return os.Getenv("HOME")
}
