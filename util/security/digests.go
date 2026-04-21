package security

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"io"
)

// Md5 return md5 hash string
func Md5(str string) string {
	m := md5.New()
	_, _ = io.WriteString(m, str)
	return fmt.Sprintf("%x", m.Sum(nil))
}

func Sha256(str string) string {
	m := sha256.New()
	_, _ = io.WriteString(m, str)
	return fmt.Sprintf("%x", m.Sum(nil))
}

func Sha512(str string) string {
	m := sha512.New()
	_, _ = io.WriteString(m, str)
	return fmt.Sprintf("%x", m.Sum(nil))
}

// 使用sha256的Hmac散列算法
func HmacSha256(msg string, key string) string {
	k := []byte(key)
	mac := hmac.New(sha256.New, k)
	io.WriteString(mac, msg)
	return fmt.Sprintf("%x", mac.Sum(nil))
}

// Hmac returns HMAC bytes for body with the given key.
func Hmac(key []byte, body string) []byte {
	h := hmac.New(sha256.New, key)
	io.WriteString(h, body)
	return h.Sum(nil)
}

// HmacBase64 returns the base64 encoded string of HMAC for body with the given key.
func HmacBase64(key []byte, body string) string {
	return base64.StdEncoding.EncodeToString(Hmac(key, body))
}
