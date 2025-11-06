package strutil

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// IsEmpty 判断字符串是否为空（去除空白字符后）
func IsEmpty(s string) bool {
	return len(strings.TrimSpace(s)) == 0
}

// IsNotEmpty 判断字符串是否非空
func IsNotEmpty(s string) bool {
	return !IsEmpty(s)
}

// IsBlank 判断字符串是否为空白（包括空字符串、空格、制表符等）
func IsBlank(s string) bool {
	if len(s) == 0 {
		return true
	}
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// IsNotBlank 判断字符串是否非空白
func IsNotBlank(s string) bool {
	return !IsBlank(s)
}

// HasEmpty 判断多个字符串中是否有空的
func HasEmpty(strs ...string) bool {
	for _, s := range strs {
		if IsEmpty(s) {
			return true
		}
	}
	return false
}
// Format 字符串格式化，类似于 fmt.Sprintf
func Format(template string, args ...interface{}) string {
	return fmt.Sprintf(template, args...)
}

// Sub 字符串截取
func Sub(s string, start, end int) string {
	runes := []rune(s)
	length := len(runes)
	
	if start < 0 {
		start = 0
	}
	if end > length {
		end = length
	}
	if start >= end {
		return ""
	}
	
	return string(runes[start:end])
}

// Repeat 字符串重复
func Repeat(s string, count int) string {
	if count <= 0 {
		return ""
	}
	return strings.Repeat(s, count)
}

// RemovePrefix 移除前缀
func RemovePrefix(s, prefix string) string {
	return strings.TrimPrefix(s, prefix)
}

// RemoveSuffix 移除后缀
func RemoveSuffix(s, suffix string) string {
	return strings.TrimSuffix(s, suffix)
}

// Reverse 字符串反转
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ToCamelCase 转换为驼峰命名
func ToCamelCase(s string) string {
	// 处理下划线和短横线分隔的字符串
	re := regexp.MustCompile(`[_-]+`)
	words := re.Split(s, -1)
	
	if len(words) == 0 {
		return s
	}
	
	result := strings.ToLower(words[0])
	for i := 1; i < len(words); i++ {
		if len(words[i]) > 0 {
			result += strings.ToUpper(string(words[i][0])) + strings.ToLower(words[i][1:])
		}
	}
	return result
}

// ToSnakeCase 转换为蛇形命名
func ToSnakeCase(s string) string {
	// 在大写字母前插入下划线
	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	snake := re.ReplaceAllString(s, `${1}_${2}`)
	
	// 替换空格和短横线为下划线
	re2 := regexp.MustCompile(`[\s-]+`)
	snake = re2.ReplaceAllString(snake, "_")
	
	return strings.ToLower(snake)
}