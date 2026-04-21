package base

import (
	"database/sql"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

var WhiteSpace = []rune{'\n', '\t', '\f', '\v', ' '}

type StringUtil struct {
}

func (util StringUtil) StartWith(s, prefix string) bool {
	return strings.HasPrefix(s, prefix)
}

func (util StringUtil) EndsWith(s, suffix string) bool {
	return strings.HasSuffix(s, suffix)
}

func (util StringUtil) IsEmpty(s string) bool {
	if s == "" || strings.TrimSpace(s) == "" || len(s) == 0 {
		return true
	}
	return false
}

func (util StringUtil) IsNotEmpty(s string) bool {
	return !util.IsEmpty(s)
}

// AsString converts interface as string
func (util StringUtil) AsString(src interface{}) string {
	switch v := src.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	case *sql.NullString:
		return v.String
	case *sql.NullInt32:
		return fmt.Sprintf("%d", v.Int32)
	case *sql.NullInt64:
		return fmt.Sprintf("%d", v.Int64)
	}
	rv := reflect.ValueOf(src)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 64)
	case reflect.Float32:
		return strconv.FormatFloat(rv.Float(), 'g', -1, 32)
	case reflect.Bool:
		return strconv.FormatBool(rv.Bool())
	}
	return fmt.Sprintf("%v", src)
}

// StringToBytes converts string to byte slice without a memory allocation.
func (util StringUtil) StringToBytes(s string) []byte {
	return *(*[]byte)(unsafe.Pointer(
		&struct {
			string
			Cap int
		}{s, len(s)},
	))
}

// BytesToString converts byte slice to string without a memory allocation.
func (util StringUtil) BytesToString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

func (util StringUtil) BytesToString2(b []byte) string {
	return string(b)
}

func (util StringUtil) StringToBytes2(s string) []byte {
	return []byte(s)
}

// IndexNoCase index a string in a string with no care of capitalize
func IndexNoCase(s, sep string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(sep))
}

// SplitNoCase split a string by a separator with no care of capitalize
func (util StringUtil) SplitNoCase(s, sep string) []string {
	idx := IndexNoCase(s, sep)
	if idx < 0 {
		return []string{s}
	}
	return strings.Split(s, s[idx:idx+len(sep)])
}

// SplitNNoCase split n by a separator with no care of capitalize
func (util StringUtil) SplitNNoCase(s, sep string, n int) []string {
	idx := IndexNoCase(s, sep)
	if idx < 0 {
		return []string{s}
	}
	return strings.SplitN(s, s[idx:idx+len(sep)], n)
}

func (StringUtil) RegSplit(text string, regexSplit string) []string {
	reg := regexp.MustCompile(regexSplit)
	indexes := reg.FindAllStringIndex(text, -1)
	lastStart := 0
	result := make([]string, len(indexes)+1)
	for i, element := range indexes {
		result[i] = text[lastStart:element[0]]
		lastStart = element[1]
	}
	result[len(indexes)] = text[lastStart:]
	return result
}

// IsMatchPattern is used to determine whether pattern
// and value match with wildcards currently supported *
func (StringUtil) IsMatchPattern(pattern string, value string) bool {
	if "*" == pattern {
		return true
	}
	if len(pattern) == 0 && len(value) == 0 {
		return true
	}
	if len(pattern) == 0 || len(value) == 0 {
		return false
	}
	i := strings.LastIndex(pattern, "*")
	switch i {
	case -1:
		// doesn't find "*"
		return value == pattern
	case len(pattern) - 1:
		// "*" is at the end
		return strings.HasPrefix(value, pattern[0:i])
	case 0:
		// "*" is at the beginning
		return strings.HasSuffix(value, pattern[1:])
	default:
		// "*" is in the middle
		prefix := pattern[0:i]
		suffix := pattern[i+1:]
		return strings.HasPrefix(value, prefix) && strings.HasSuffix(value, suffix)
	}
}

// StringContains check if an array contains a specific value
func (StringUtil) StringContains(array []string, needle string) bool {
	for _, val := range array {
		if val == needle {
			return true
		}
	}
	return false
}

// Title returns a string value with s[0] which has been convert into upper case that
// there are not empty input text
func (StringUtil) Title(s string) string {
	if len(s) == 0 {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}

// Untitle returns a string value with s[0] which has been convert into lower case that
// there are not empty input text
func (StringUtil) Untitle(s string) string {
	if len(s) == 0 {
		return s
	}

	return strings.ToLower(s[:1]) + s[1:]
}

// IsNumeric checks whether the given string s is numeric.
// Note that float string like "123.456" is also numeric.
func (StringUtil) IsNumeric(s string) bool {
	var (
		dotCount = 0
		length   = len(s)
	)
	if length == 0 {
		return false
	}
	for i := 0; i < length; i++ {
		if s[i] == '-' && i == 0 {
			continue
		}
		if s[i] == '.' {
			dotCount++
			if i > 0 && i < length-1 {
				continue
			} else {
				return false
			}
		}
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	if dotCount > 1 {
		return false
	}
	return true
}

// LenRune returns string length of unicode.
func (StringUtil) LenRune(str string) int {
	return utf8.RuneCountInString(str)
}

// IsEmptyOrSpace returns true if the length of the string value is 0 after call strings.TrimSpace, or else returns false
func (StringUtil) IsEmptyOrSpace(s string) bool {
	if len(s) == 0 {
		return true
	}
	if strings.TrimSpace(s) == "" {
		return true
	}
	return false
}

func (StringUtil) ContainsAny(s string, runes ...rune) bool {
	if len(runes) == 0 {
		return true
	}
	tmp := make(map[rune]struct{}, len(runes))
	for _, r := range runes {
		tmp[r] = struct{}{}
	}

	for _, r := range s {
		if _, ok := tmp[r]; ok {
			return true
		}
	}
	return false
}

func (util StringUtil) ContainsWhiteSpace(s string) bool {
	return util.ContainsAny(s, WhiteSpace...)
}

// ReplaceAll calls the strings.ReplaceAll
func (StringUtil) ReplaceAll(source, old, new string) string {
	return strings.Replace(source, old, new, -1)
}

func (StringUtil) MultiSplit(s string, seps string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return strings.ContainsRune(seps, r)
	})
}

func (StringUtil) DeleteExtraSpace(s string) string {
	if s == "" {
		return ""
	}
	//匹配一个或多个空白符的正则表达式
	reg := regexp.MustCompile("[ \\f\\r\\t\\v]+")
	return reg.ReplaceAllString(s, " ")
}

func (StringUtil) IsSubsequence(s, t string) bool {
	n := len(s)
	m := len(t)
	i := 0
	j := 0
	for ; i < n && j < m; j++ {
		if s[i] == t[j] {
			i++
		}
	}
	return i == n
}

func (StringUtil) ContainsAnyString(s string, keywords []string) bool {
	for _, keyword := range keywords {
		if strings.Contains(s, keyword) {
			return true
		}
	}
	return false
}

func (StringUtil) ContainsChinese(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Scripts["Han"], r) {
			return true
		}
	}
	return false
}
