package vendorMapper

import (
	"errors"
	"github.com/sirupsen/logrus"
)

// noc 厂商code转换为 nomc code
func Mapper(nocCode string) string {
	var result string
	switch nocCode {
	case "HUAWEI":
		result = "HW"
	case "H3C":
		result = "H3C"
	case "RUIJIE":
		result = "RuiJie"
	default:
		result = nocCode
	}
	return result
}

// 检查厂商是否厂商列表中
func CheckVendor(vendor string) error {
	logrus.Infof("CheckVendor :%s", vendor)
	if _, ok := vendorMap[vendor]; !ok {
		return errors.New("vendor not found")
	}
	return nil
}

const (
	NOMCDeviceVendorHUAWEI    = "HW"
	NOMCDeviceVendorHUAWEI_V2 = "HUAWEI"
	NOMCDeviceVendorH3C       = "H3C"
	NOMCDeviceVendorRUIJIE    = "RuiJie"
	NOMCDeviceVendorRUIJIE_v2 = "RUIJIE"
	NOMCDeviceVendorJUNIPER   = "JUNIPER"
	NOMCDeviceVendorCISCO     = "Cisco"
	NOMCDeviceVendorARISTA    = "ARISTA"
	NOMCDeviceVendorUNKNOWN   = "unknown"
)

var vendorMap = map[string]struct{}{
	"HUAWEI":  {},
	"HW":      {},
	"H3C":     {},
	"RuiJie":  {},
	"RUIJIE":  {},
	"JUNIPER": {},
	"Cisco":   {},
}
