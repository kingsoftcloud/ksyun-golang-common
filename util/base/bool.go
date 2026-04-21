package base

import (
	"strconv"
	"strings"
)

// StringToBool converts a string to a boolean ignoring errors
func StringToBool(s string) bool {
	b, _ := strconv.ParseBool(strings.ToLower(strings.TrimSpace(s)))
	return b
}
