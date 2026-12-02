package expr

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// urlCanonicalPath normalizes an escaped absolute path without turning encoded
// separators into path boundaries. Signing callers choose their trailing-slash
// policy; this function never changes the actual outbound URL.
func urlCanonicalPath(raw string) (string, error) {
	if len(raw) > 65536 || raw != "" && !strings.HasPrefix(raw, "/") {
		return "", fmt.Errorf("invalid path")
	}
	parts := []string{}
	trailing := strings.HasSuffix(raw, "/") || strings.HasSuffix(raw, "/.") || strings.HasSuffix(raw, "/..")
	for _, segment := range strings.Split(raw, "/") {
		value, err := url.PathUnescape(segment)
		if err != nil {
			return "", err
		}
		switch value {
		case "", ".":
			continue
		case "..":
			if len(parts) > 0 {
				parts = parts[:len(parts)-1]
			}
		default:
			parts = append(parts, rfc3986Escape(value))
		}
	}
	normalized := "/" + strings.Join(parts, "/")
	if trailing && len(parts) > 0 {
		normalized += "/"
	}
	return normalized, nil
}

// urlCanonicalQuery encodes query keys and values as RFC 3986 components and
// orders encoded names. Repeated values retain their original wire order.
func urlCanonicalQuery(raw string) (string, error) {
	if len(raw) > 65536 {
		return "", fmt.Errorf("query too large")
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return "", err
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return rfc3986Escape(keys[i]) < rfc3986Escape(keys[j]) })
	pairs := []string{}
	for _, key := range keys {
		for _, value := range values[key] {
			pairs = append(pairs, rfc3986Escape(key)+"="+rfc3986Escape(value))
		}
	}
	return strings.Join(pairs, "&"), nil
}

func rfc3986Escape(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}
