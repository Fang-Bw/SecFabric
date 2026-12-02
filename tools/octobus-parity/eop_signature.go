package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
)

func verifyEOPSignature(r RecordedRequest, secret map[string]any) ([]string, error) {
	ak, _ := secret["ak"].(string)
	sk, _ := secret["sk"].(string)
	fields := []string{"eop-authorization", "eop-date", "ctyun-eop-request-id"}
	for _, name := range fields {
		if len(r.Headers[name]) != 1 || r.Headers[name][0] == "" {
			return nil, fmt.Errorf("EOP requires single-valued signing headers")
		}
	}
	date := r.Headers["eop-date"][0]
	if _, err := time.Parse("20060102T150405Z", date); err != nil || ak == "" || sk == "" {
		return nil, fmt.Errorf("invalid EOP signing inputs")
	}
	message := strings.Join([]string{
		"ctyun-eop-request-id:" + r.Headers["ctyun-eop-request-id"][0],
		"eop-date:" + date, "", eopCanonicalQuery(r.Query), digestSHA256(r.RawBody),
	}, "\n")
	key := []byte(sk)
	for _, input := range []string{date, ak, date[:8], message} {
		mac := hmac.New(sha256.New, key)
		_, _ = mac.Write([]byte(input))
		key = mac.Sum(nil)
	}
	expected := ak + " Headers=ctyun-eop-request-id;eop-date Signature=" + base64.StdEncoding.EncodeToString(key)
	if !hmac.Equal([]byte(expected), []byte(r.Headers["eop-authorization"][0])) {
		return nil, fmt.Errorf("EOP signature mismatch")
	}
	return []string{"headers/eop-authorization", "headers/eop-date", "headers/ctyun-eop-request-id"}, nil
}

// The observed EOP protocol orders unescaped keys as UTF-16, then RFC3986
// encoded values. Preserve repeated values on the wire for later comparison.
func eopCanonicalQuery(query map[string][]string) string {
	keys := sortedQueryKeys(query)
	slices.SortFunc(keys, func(a, b string) int { return slices.Compare(utf16.Encode([]rune(a)), utf16.Encode([]rune(b))) })
	pairs := []string{}
	for _, key := range keys {
		values := make([]string, 0, len(query[key]))
		for _, value := range query[key] {
			values = append(values, strings.ReplaceAll(url.QueryEscape(value), "+", "%20"))
		}
		slices.Sort(values)
		for _, value := range values {
			pairs = append(pairs, key+"="+value)
		}
	}
	return strings.Join(pairs, "&")
}
