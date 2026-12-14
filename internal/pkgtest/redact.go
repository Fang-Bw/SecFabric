package pkgtest

import (
	"fmt"
	"hash/fnv"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	redactTimestampPatterns = []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	redactEmailRegex  = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	redactSecretHints = []string{
		"password", "passwd", "secret", "token", "api_key", "apikey",
		"app_secret", "app_key", "authorization", "cookie", "credential",
		"private_key", "access_key", "secret_key",
	}
)

// SanitizeFixtureMap 对抓包返回的 Map 结构执行确定性、保持 JSON 类型的匿名化脱敏，不修改调用方原始 map。
func SanitizeFixtureMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = SanitizeFixtureValue(k, v)
	}
	return out
}

// SanitizeFixtureValue 将真实设备抓取的样本值确定性转换为可安全提交至测试夹具的值：
// - 保留 nil、数字、布尔、时间戳及普通枚举/类型字符串；
// - 将私网/公网 IPv4 映射为 RFC 5737 192.0.2.x（保留既有 192.0.2/198.51.100/203.0.113 测试网 IP），IPv6 映射为 2001:db8::/32；
// - 将凭据类字段、邮箱与真实域名替换为 fake-redacted-* / *.example(.invalid)。
func SanitizeFixtureValue(key string, v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return val
	case map[string]any:
		return SanitizeFixtureMap(val)
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = SanitizeFixtureValue(key, item)
		}
		return out
	case string:
		return sanitizeFixtureString(key, val)
	default:
		return sanitizeFixtureString(key, fmt.Sprint(val))
	}
}

func sanitizeFixtureString(key, s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return s
	}
	if isSecretFixtureKey(key) {
		return "fake-redacted-" + shortHash(key+":"+trimmed)
	}
	for _, layout := range redactTimestampPatterns {
		if _, err := time.Parse(layout, trimmed); err == nil {
			return s
		}
	}
	if addr, err := netip.ParseAddr(trimmed); err == nil {
		return sanitizeAddr(addr)
	}
	if prefix, err := netip.ParsePrefix(trimmed); err == nil {
		return fmt.Sprintf("%s/%d", sanitizeAddr(prefix.Addr()), prefix.Bits())
	}
	if redactEmailRegex.MatchString(trimmed) {
		return fmt.Sprintf("user-%s@example.invalid", shortHash(trimmed))
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		if u, err := url.Parse(trimmed); err == nil && u.Host != "" {
			u.User = nil
			if port := u.Port(); port != "" {
				u.Host = fmt.Sprintf("device-%s.example:%s", shortHash(u.Hostname()), port)
			} else {
				u.Host = fmt.Sprintf("device-%s.example", shortHash(u.Hostname()))
			}
			return u.String()
		}
	}
	if strings.Contains(strings.ToLower(key), "host_name") || strings.EqualFold(strings.TrimSpace(key), "hostname") {
		if !strings.HasPrefix(strings.ToUpper(trimmed), "HOST-") {
			return "HOST-" + strings.ToUpper(shortHash(trimmed))
		}
	}
	return s
}

func isSecretFixtureKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	if lower == "iv" {
		return true
	}
	for _, hint := range redactSecretHints {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}

func sanitizeAddr(addr netip.Addr) string {
	if addr.Is4() {
		b := addr.As4()
		// 已在 RFC 5737 测试网段的地址保持原值，便于回归用例直接复用。
		if (b[0] == 192 && b[1] == 0 && b[2] == 2) ||
			(b[0] == 198 && b[1] == 51 && b[2] == 100) ||
			(b[0] == 203 && b[1] == 0 && b[2] == 113) {
			return addr.String()
		}
		h := fnv.New32a()
		_, _ = h.Write(b[:])
		octet := int(h.Sum32()%253) + 1
		return fmt.Sprintf("192.0.2.%d", octet)
	}
	if addr.Is6() {
		b := addr.As16()
		if b[0] == 0x20 && b[1] == 0x01 && b[2] == 0x0d && b[3] == 0xb8 {
			return addr.String()
		}
		return fmt.Sprintf("2001:db8::%s", shortHash(addr.String())[:4])
	}
	return addr.String()
}

func shortHash(input string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(input))
	return fmt.Sprintf("%06x", h.Sum32()&0xffffff)
}
