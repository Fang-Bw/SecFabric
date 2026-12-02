// Package usg6000e provides a synthetic Huawei address-group RESTCONF endpoint.
package usg6000e

import (
	"encoding/xml"
	"io"
	"net/http"
	"net/netip"
	"strings"
)

type group struct {
	XMLName     xml.Name  `xml:"addr-group"`
	Description string    `xml:"desc"`
	Elements    []element `xml:"elements"`
}
type element struct {
	ID   int    `xml:"elem-id"`
	IPv4 string `xml:"address-ipv4"`
	IPv6 string `xml:"address-ipv6"`
}

// New accepts the synthetic username demo and a caller-supplied password.
// It never seeds addresses and exposes no invented read or health endpoint.
func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yang-data+xml")
		if r.Method != "PUT" || !strings.HasPrefix(r.URL.Path, "/restconf/data/huawei-address-set:address-set/addr-group=") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		user, password, ok := r.BasicAuth()
		if !ok || user != "demo" || password != credential {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, "<error>unauthorized</error>")
			return
		}
		if r.Header.Get("Content-Type") != "application/yang-data+xml" {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			return
		}
		var input group
		decoder := xml.NewDecoder(io.LimitReader(r.Body, 64<<10))
		if err := decoder.Decode(&input); err != nil || !validGroup(input) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if _, err := decoder.Token(); err != io.EOF {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, "<result><updated>true</updated></result>")
	})
}
func validGroup(input group) bool {
	if len(input.Elements) > 2 {
		return false
	}
	v4, v6 := 0, 0
	for index, item := range input.Elements {
		if item.ID != index+1 || (item.IPv4 == "") == (item.IPv6 == "") {
			return false
		}
		if item.IPv4 != "" {
			v4++
			if v6 > 0 || !validPrefix(item.IPv4, 32, true) {
				return false
			}
		} else {
			v6++
			if !validPrefix(item.IPv6, 64, false) {
				return false
			}
		}
	}
	return v4 <= 1 && v6 <= 1
}
func validPrefix(value string, bits int, ipv4 bool) bool {
	prefix, err := netip.ParsePrefix(value)
	return err == nil && prefix.Bits() == bits && prefix.Addr().Is4() == ipv4
}
