package main

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Only explicit literal-IP HTTP origins are supported by this laboratory tool.
// Rejecting DNS and CONNECT prevents rebinding and uninspectable proxy tunnels.
type outbound struct {
	origins   map[string]bool
	transport *http.Transport
	mu        sync.Mutex
	last      time.Time
}

func newOutbound(origins []string) (*outbound, error) {
	if len(origins) == 0 {
		return nil, errors.New("explicit allow-origin is required")
	}
	o := &outbound{origins: map[string]bool{}, transport: &http.Transport{Proxy: nil, ResponseHeaderTimeout: 20 * time.Second}}
	for _, origin := range origins {
		u, err := url.Parse(origin)
		if err != nil || u.Scheme != "http" || net.ParseIP(u.Hostname()) == nil || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.Port() == "" {
			return nil, errors.New("allow-origin requires a literal IP HTTP origin with an explicit port")
		}
		port, err := strconv.Atoi(u.Port())
		if err != nil || port < 1 || port > 65535 {
			return nil, errors.New("invalid origin port")
		}
		if net.ParseIP(u.Hostname()).IsLoopback() && port >= 8080 && port <= 8083 {
			return nil, errors.New("reserved origin denied")
		}
		o.origins[u.Scheme+"://"+u.Host] = true
	}
	return o, nil
}
func (o *outbound) allowed(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.User == nil && o.origins[u.Scheme+"://"+u.Host]
}
func (o *outbound) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == "CONNECT" || !o.allowed(r.URL.String()) {
		http.Error(w, "origin denied", 403)
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	wait := time.Until(o.last.Add(510 * time.Millisecond))
	if wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-r.Context().Done():
			return
		case <-timer.C:
		}
	}
	o.last = time.Now()
	request := r.Clone(r.Context())
	request.RequestURI = ""
	request.Header.Del("Proxy-Authorization")
	request.Header.Del("Proxy-Connection")
	response, err := o.transport.RoundTrip(request)
	if err != nil {
		http.Error(w, "upstream transport failed", 502)
		return
	}
	defer response.Body.Close()
	for k, values := range response.Header {
		if strings.EqualFold(k, "Connection") {
			continue
		}
		for _, value := range values {
			w.Header().Add(k, value)
		}
	}
	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(response.Body, 4<<20))
}
