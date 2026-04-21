package security

func GenerateKsyunGateWaySK(salt, ak string) string {
	return Md5(ak + salt)
}
