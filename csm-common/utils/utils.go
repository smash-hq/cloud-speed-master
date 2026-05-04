package utils

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// JoinStrings 将字符串数组用分隔符连接
func JoinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	return strings.Join(strs, sep)
}

// SplitStrings 将分隔的字符串拆分为数组
func SplitStrings(str, sep string) []string {
	if str == "" {
		return []string{}
	}
	return strings.Split(str, sep)
}

// ToJSON 将对象转换为 JSON 字符串
func ToJSON(v interface{}) string {
	data, _ := json.MarshalIndent(v, "", "  ")
	return string(data)
}

// StatusString 将状态码转换为字符串
func StatusString(status int32) string {
	switch status {
	case 0:
		return "configuring"
	case 1:
		return "active"
	case 2:
		return "pending"
	default:
		return "unknown"
	}
}

// IsZeroCode 判断响应码是否为"0"，支持int、float、string类型
func IsZeroCode(code interface{}) bool {
	switch v := code.(type) {
	case int:
		return v == 0
	case int64:
		return v == 0
	case float64:
		return v == 0
	case float32:
		return v == 0
	case string:
		return v == "0"
	default:
		return false
	}
}

// BoolToPointer bool 转为 *bool
func BoolToPointer(s bool) *bool {
	return &s
}

// StringToPointer string 转为 *string
func StringToPointer(s string) *string {
	return &s
}

// ExtractIDFromURL 从 cdnetwork 的证书 URL(Location) --> https://api.cdnetworks.com/api/ssl/certificate/100166 的 URL 中提取末尾 CertificateID 并转为 int
func ExtractIDFromURL(rawURL string) (int, error) {
	// 1. 解析 URL（可选，用于校验格式）
	u, err := url.Parse(rawURL)
	if err != nil {
		return 0, fmt.Errorf("invalid URL: %w", err)
	}

	// 2. 获取路径部分（如 "/api/ssl/certificate/100166"）
	path := u.Path

	// 3. 去除末尾斜杠（避免空字符串）
	path = strings.TrimSuffix(path, "/")

	// 4. 按 '/' 分割，取最后一段
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		return 0, fmt.Errorf("URL path is empty")
	}

	lastPart := parts[len(parts)-1]
	if lastPart == "" {
		return 0, fmt.Errorf("last part of URL path is empty")
	}

	// 5. 转为整数
	id, err := strconv.Atoi(lastPart)
	if err != nil {
		return 0, fmt.Errorf("last part is not a valid integer: %q", lastPart)
	}

	return id, nil
}

// GetSecondLevelDomain 获取二级域名
// 例如：www.example.com -> example.com
// api.sub.example.co.uk -> example.co.uk
//
// 优化说明：
// 1. 使用 strings.CutSuffix 替代 TrimSuffix（Go 1.20+）
// 2. 简化两级后缀处理逻辑
// 3. 添加更多常见两级后缀
func GetSecondLevelDomain(domain string) string {
	if domain == "" {
		return ""
	}

	// 去除末尾的点（如果有）
	domain, _ = strings.CutSuffix(domain, ".")

	// 分割域名部分
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return ""
	}

	// 常见的两级后缀
	twoLevelTLDs := map[string]bool{
		// 英国
		"co.uk": true, "gov.uk": true, "org.uk": true, "ac.uk": true,
		// 中国
		"com.cn": true, "gov.cn": true, "edu.cn": true, "net.cn": true,
		// 台湾
		"com.tw": true, "edu.tw": true, "gov.tw": true, "org.tw": true,
		// 香港
		"com.hk": true, "edu.hk": true, "gov.hk": true, "org.hk": true,
		// 澳大利亚
		"com.au": true, "edu.au": true, "gov.au": true, "org.au": true,
		// 日本
		"co.jp": true, "ne.jp": true, "ac.jp": true, "go.jp": true, "or.jp": true,
		// 韩国
		"co.kr": true, "ne.kr": true, "ac.kr": true, "go.kr": true, "or.kr": true,
		// 印度
		"co.in": true, "gov.in": true, "edu.in": true, "ac.in": true,
		// 巴西
		"com.br": true, "gov.br": true, "edu.br": true, "net.br": true,
		// 墨西哥
		"com.mx": true, "edu.mx": true, "gob.mx": true, "org.mx": true,
		// 新西兰
		"co.nz": true, "org.nz": true, "ac.nz": true, "govt.nz": true,
		// 南非
		"co.za": true, "org.za": true, "ac.za": true, "gov.za": true,
	}

	// 检查是否有两级后缀
	if len(parts) >= 3 {
		lastTwo := parts[len(parts)-2] + "." + parts[len(parts)-1]
		if twoLevelTLDs[lastTwo] && len(parts) >= 4 {
			// 返回三级域名（如 www.example.co.uk -> example.co.uk）
			return parts[len(parts)-3] + "." + lastTwo
		}
	}

	// 默认返回最后两部分（如 www.example.com -> example.com）
	return parts[len(parts)-2] + "." + parts[len(parts)-1]
}

// Contains 检查字符串切片是否包含指定字符串
// 注意：此函数已废弃，建议使用 strings.Contains 或直接使用 range 循环
// Deprecated: Use standard library functions instead
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// IsValidDomain 验证域名格式是否有效
func IsValidDomain(domain string) bool {
	if domain == "" || len(domain) > 253 {
		return false
	}

	// 域名不能以点开头或结尾（除了 FQDN 的最后一点）
	if strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") && len(domain) > 1 {
		return false
	}

	// 域名只能包含字母、数字、连字符和点
	for _, ch := range domain {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '-' || ch == '.') {
			return false
		}
	}

	// 标签（label）不能以连字符开头或结尾
	labels := strings.Split(strings.TrimSuffix(domain, "."), ".")
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return false
		}
		if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
	}

	return true
}

// NormalizeDomain 规范化域名（转小写，去除末尾点）
func NormalizeDomain(domain string) string {
	domain = strings.ToLower(domain)
	domain, _ = strings.CutSuffix(domain, ".")
	return domain
}

func StringToInt(id string) (int, error) {
	return strconv.Atoi(id)
}

// NormalizeDNSRecordName 规范化 DNS 记录名称
func NormalizeDNSRecordName(name, domain string) string {
	if name == "" {
		return "@"
	}

	// 替换二级域名,只保留二级域名之前的内容
	trimDomain := strings.TrimRight(domain, ".")
	if strings.Contains(name, trimDomain) {
		name = strings.Replace(name, trimDomain, "", 1)
		// 去掉结束的点
		name = strings.TrimRight(name, ".")
	}

	return name
}

func PointerToUint64(v *uint64) uint64 {
	if v == nil {
		return 0
	}
	return *v
}

// GetStringValue 安全获取字符串指针的值
func getStringValue(str *string) string {
	if str != nil {
		return *str
	}
	return ""
}

// ParseTime 解析时间字符串为 time.Time
func ParseTime(timeStr *string, defaultTime time.Time) time.Time {
	if timeStr == nil || *timeStr == "" {
		return defaultTime
	}

	// 尝试 RFC3339 格式
	if t, err := time.Parse(time.RFC3339, *timeStr); err == nil {
		return t
	}

	// 尝试常见的时间格式
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006/01/02 15:04:05",
		"2006-01-02",
		time.RFC3339Nano,
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, *timeStr); err == nil {
			return t
		}
	}

	return defaultTime
}

// UnixToStr 将 Unix 时间戳（秒）转换为格式化时间字符串 (yyyy-MM-dd HH:mm:ss)
func UnixToStr(unixSec int64) string {
	if unixSec == 0 {
		return ""
	}
	return time.Unix(unixSec, 0).Format("2006-01-02 15:04:05")
}

// ParseDateToUnix  将日期字符串(YYYY-MM-DD)转换为 Unix 时间戳(秒)
// 例如："2025-07-19" -> 1752854400 (2025-07-19 00:00:00 CST/UTC+8)
func ParseDateToUnix(dateStr string) (int64, error) {
	if dateStr == "" {
		return 0, nil
	}
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.ParseInLocation(format, dateStr, time.Local); err == nil {
			return t.Unix(), nil
		}
	}
	// 返回 Unix 时间戳(秒)
	return 0, nil
}

// IsUsernameValid 平台用户名称合法性校验
// 规则：
// 1. 长度：3-32个字符
// 2. 允许字符：字母、数字、下划线、连字符、点号
// 3. 必须以字母或数字开头和结尾
// 4. 不能包含连续的特殊字符（__、--、..）
// 5. 不能是保留关键字（admin、root、system等）
func IsUsernameValid(username string) bool {
	if username == "" {
		return false
	}

	// 长度限制
	if len(username) < 3 || len(username) > 32 {
		return false
	}

	// 必须以字母或数字开头
	if !((username[0] >= 'a' && username[0] <= 'z') ||
		(username[0] >= 'A' && username[0] <= 'Z') ||
		(username[0] >= '0' && username[0] <= '9')) {
		return false
	}

	// 必须以字母或数字结尾
	lastChar := username[len(username)-1]
	if !((lastChar >= 'a' && lastChar <= 'z') ||
		(lastChar >= 'A' && lastChar <= 'Z') ||
		(lastChar >= '0' && lastChar <= '9')) {
		return false
	}

	// 只能包含字母、数字、下划线、连字符、点号
	for _, ch := range username {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '_' || ch == '-' || ch == '.') {
			return false
		}
	}

	// 不能包含连续的特殊字符
	if strings.Contains(username, "__") || strings.Contains(username, "--") ||
		strings.Contains(username, "..") || strings.Contains(username, "_.") ||
		strings.Contains(username, "._") || strings.Contains(username, "-.") ||
		strings.Contains(username, ".-") || strings.Contains(username, "_-") ||
		strings.Contains(username, "-_") {
		return false
	}

	// 检查保留关键字
	reservedNames := map[string]bool{
		"admin":         true,
		"root":          true,
		"system":        true,
		"guest":         true,
		"support":       true,
		"help":          true,
		"info":          true,
		"contact":       true,
		"service":       true,
		"operator":      true,
		"master":        true,
		"webmaster":     true,
		"postmaster":    true,
		"hostmaster":    true,
		"usenet":        true,
		"news":          true,
		"www":           true,
		"ftp":           true,
		"mail":          true,
		"email":         true,
		"security":      true,
		"abuse":         true,
		"noc":           true,
		"test":          true,
		"null":          true,
		"undefined":     true,
		"localhost":     true,
		"anonymous":     true,
		"moderator":     true,
		"administrator": true,
		"superuser":     true,
		"sysadmin":      true,
		"team":          true,
		"staff":         true,
		"user":          true,
		"users":         true,
		"account":       true,
		"accounts":      true,
		"login":         true,
		"signin":        true,
		"signout":       true,
		"signup":        true,
		"register":      true,
	}

	if reservedNames[strings.ToLower(username)] {
		return false
	}

	return true
}

// IsValidPhone 国际手机号合法性校验
// 支持格式：
// 1. 带国家码：+86 13800138000, +1 2025551234, +44 20 7946 0958
// 2. 不带国家码（默认中国）：13800138000
// 3. 带括号：+86(13800138000), (123)456-7890
// 4. 带分隔符：空格、连字符、点号
// 规则：
// 1. 总长度：7-15位数字（不含国家码和符号）
// 2. 国家码：1-3位数字
// 3. 号码部分：7-15位数字
// 4. 允许的符号：+、()、空格、-、.
func IsValidPhone(phone string) bool {
	if phone == "" {
		return false
	}

	// 移除所有允许的符号，只保留数字
	digits := strings.Builder{}
	hasPlus := false

	for i, ch := range phone {
		switch ch {
		case '+':
			if i != 0 {
				return false // +号只能在开头
			}
			hasPlus = true
		case '(', ')', ' ', '-', '.':
			continue
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			digits.WriteRune(ch)
		default:
			return false // 包含非法字符
		}
	}

	digitStr := digits.String()
	digitLen := len(digitStr)

	// 数字总长度限制：7-15位（不含国家码）或 8-15位（含国家码）
	if hasPlus {
		// 带国家码的情况
		if digitLen < 8 || digitLen > 15 {
			return false
		}
	} else {
		// 不带国家码的情况（默认中国手机号）
		if digitLen < 7 || digitLen > 15 {
			return false
		}
	}

	// 如果包含国家码，验证国家码合法性
	if hasPlus {
		// 提取国家码（1-3位）
		countryCodeLen := 1
		if digitLen > 10 {
			// 尝试不同的国家码长度
			for i := 3; i >= 1; i-- {
				if digitLen-i >= 7 {
					countryCodeLen = i
					break
				}
			}
		}

		countryCode := digitStr[:countryCodeLen]
		// 国家码不能是0或00开头
		if strings.HasPrefix(countryCode, "0") {
			return false
		}
	}

	// 验证中国手机号格式（11位，1开头，第二位3-9）
	if digitLen == 11 && strings.HasPrefix(digitStr, "1") {
		if len(digitStr) >= 2 {
			secondDigit := digitStr[1]
			if secondDigit < '3' || secondDigit > '9' {
				return false
			}
		}
	}

	// 美国/加拿大手机号（国家码+1，10位）
	if hasPlus && strings.HasPrefix(digitStr, "1") && digitLen == 11 {
		// 区号不能以0或1开头
		areaCode := digitStr[1:4]
		if areaCode[0] == '0' || areaCode[0] == '1' {
			return false
		}
		// 交换码不能以0或1开头
		exchangeCode := digitStr[4:7]
		if exchangeCode[0] == '0' || exchangeCode[0] == '1' {
			return false
		}
	}

	return true
}

// GetCountryCode 从手机号中提取国家码
// 返回：国家码（数字部分）、号码主体、是否成功
func GetCountryCode(phone string) (countryCode, number string, ok bool) {
	if phone == "" {
		return "", "", false
	}

	// 清理符号
	cleaned := strings.Builder{}
	hasPlus := false

	for i, ch := range phone {
		switch ch {
		case '+':
			if i != 0 {
				return "", "", false
			}
			hasPlus = true
		case '(', ')', ' ', '-', '.':
			continue
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			cleaned.WriteRune(ch)
		default:
			return "", "", false
		}
	}

	digitStr := cleaned.String()

	if !hasPlus {
		// 没有国家码，返回完整号码
		return "", digitStr, true
	}

	// 尝试提取国家码（1-3位）
	// 常见国家码：1(US/CA), 7(RU), 86(CN), 44(UK), 49(DE), 33(FR), 81(JP), 82(KR), 91(IN)
	for codeLen := 3; codeLen >= 1; codeLen-- {
		if len(digitStr) > codeLen && len(digitStr)-codeLen >= 7 {
			return digitStr[:codeLen], digitStr[codeLen:], true
		}
	}

	return "", "", false
}

// FormatDate 将 time.Time 格式化为 yyyy-MM-dd 字符串
func FormatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

// ParseDate 解析 yyyy-MM-dd 格式的日期字符串为 time.Time
func ParseDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Time{}, nil
	}
	return time.Parse("2006-01-02", dateStr)
}
