package dateutil

import (
	"fmt"
	"time"
)

// 常用日期格式
const (
	DateFormat     = "2006-01-02"
	TimeFormat     = "15:04:05"
	DateTimeFormat = "2006-01-02 15:04:05"
	ISO8601Format  = "2006-01-02T15:04:05Z07:00"
)

// Now 获取当前时间
func Now() time.Time {
	return time.Now()
}

// Parse 解析日期字符串，支持多种格式
func Parse(dateStr string) (time.Time, error) {
	formats := []string{
		DateTimeFormat,
		DateFormat,
		TimeFormat,
		ISO8601Format,
		"2006/01/02 15:04:05",
		"2006/01/02",
		"01/02/2006",
		"2006-01-02T15:04:05",
		time.RFC3339,
		time.RFC822,
	}
	
	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}
	
	return time.Time{}, fmt.Errorf("无法解析日期字符串: %s", dateStr)
}

// Format 格式化日期
func Format(t time.Time, layout string) string {
	if layout == "" {
		layout = DateTimeFormat
	}
	return t.Format(layout)
}

// BeginOfDay 获取一天的开始时间 (00:00:00)
func BeginOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// EndOfDay 获取一天的结束时间 (23:59:59)
func EndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}
// BeginOfWeek 获取一周的开始时间 (周一 00:00:00)
func BeginOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 { // 周日
		weekday = 7
	}
	days := weekday - 1
	return BeginOfDay(t.AddDate(0, 0, -days))
}

// EndOfWeek 获取一周的结束时间 (周日 23:59:59)
func EndOfWeek(t time.Time) time.Time {
	return EndOfDay(BeginOfWeek(t).AddDate(0, 0, 6))
}

// BeginOfMonth 获取一月的开始时间 (1号 00:00:00)
func BeginOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// EndOfMonth 获取一月的结束时间 (最后一天 23:59:59)
func EndOfMonth(t time.Time) time.Time {
	return EndOfDay(BeginOfMonth(t).AddDate(0, 1, -1))
}

// Age 计算年龄
func Age(birthDate time.Time) int {
	now := time.Now()
	age := now.Year() - birthDate.Year()
	
	// 如果还没到生日，年龄减1
	if now.Month() < birthDate.Month() || 
		(now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		age--
	}
	
	return age
}

// Between 计算两个时间之间的差值
func Between(start, end time.Time) time.Duration {
	return end.Sub(start)
}

// BetweenDays 计算两个时间之间的天数差
func BetweenDays(start, end time.Time) int {
	duration := Between(start, end)
	return int(duration.Hours() / 24)
}

// IsLeapYear 判断是否为闰年
func IsLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// AddDays 添加天数
func AddDays(t time.Time, days int) time.Time {
	return t.AddDate(0, 0, days)
}

// AddMonths 添加月数
func AddMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}

// AddYears 添加年数
func AddYears(t time.Time, years int) time.Time {
	return t.AddDate(years, 0, 0)
}

// IsToday 判断是否为今天
func IsToday(t time.Time) bool {
	now := time.Now()
	return t.Year() == now.Year() && t.Month() == now.Month() && t.Day() == now.Day()
}

// IsYesterday 判断是否为昨天
func IsYesterday(t time.Time) bool {
	yesterday := time.Now().AddDate(0, 0, -1)
	return t.Year() == yesterday.Year() && t.Month() == yesterday.Month() && t.Day() == yesterday.Day()
}

// IsTomorrow 判断是否为明天
func IsTomorrow(t time.Time) bool {
	tomorrow := time.Now().AddDate(0, 0, 1)
	return t.Year() == tomorrow.Year() && t.Month() == tomorrow.Month() && t.Day() == tomorrow.Day()
}