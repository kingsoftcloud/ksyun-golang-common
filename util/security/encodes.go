package security

import (
	"encoding/base64"
	"encoding/hex"
)

/**
 * Hex编码.
 */
func EncodeHex(input []byte) string {
	return hex.EncodeToString(input)
}

/**
 * Hex解码.
 */
func DecodeHex(input string) ([]byte, error) {
	return hex.DecodeString(input)
}

/**
 * Base64编码.
 */
func EncodeBase64(input []byte) string {
	return base64.StdEncoding.EncodeToString(input)
}

/**
 * Base64解码.
 */
func DecodeBase64(input string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(input)
}
