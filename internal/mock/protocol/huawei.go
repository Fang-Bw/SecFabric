package protocol

import (
	"net/url"
	"path"
	"sort"
	"strings"
)

// HuaweiSigningParts independently normalizes observed wire components using
// SC-S19. It belongs to the mock, never to the executor or CEL implementation.
func HuaweiSigningParts(u *url.URL) (string, string) {
	// Canonicalize each segment first so encoded separators stay within a segment.
	parts := strings.Split(u.EscapedPath(), "/")
	for i, part := range parts {
		decoded, err := url.PathUnescape(part)
		if err != nil {
			return "", ""
		}
		parts[i] = strings.ReplaceAll(url.QueryEscape(decoded), "+", "%20")
	}
	uri := strings.TrimSuffix(path.Clean("/"+strings.Join(parts, "/")), "/") + "/"
	values := u.Query()
	names := make([]string, 0, len(values))
	encoded := make(map[string][]string, len(values))
	for key, list := range values {
		name := strings.ReplaceAll(url.QueryEscape(key), "+", "%20")
		names = append(names, name)
		encoded[name] = list
	}
	sort.Strings(names)
	pairs := []string{}
	for _, name := range names {
		for _, value := range encoded[name] {
			pairs = append(pairs, name+"="+strings.ReplaceAll(url.QueryEscape(value), "+", "%20"))
		}
	}
	return uri, strings.Join(pairs, "&")
}
