// Package egress holds immutable deployment-level device outbound restrictions.
package egress

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	xproxy "golang.org/x/net/proxy"
)

// Config is deployment configuration, never a device field or a public DTO.
// ProxyURL may contain credentials and must not be logged or returned to clients.
type Config struct {
	ProxyURL  string
	Allowlist []string
}

// Policy treats CIDRs as literal IP rules; DNS names require domain rules.
// Domain rules are exact unless explicitly prefixed with "*." (subdomains only).
// The zero value permits every target and never reads environment proxy settings.
type Policy struct {
	proxy      *url.URL
	domains    []string
	subdomains []string
	prefixes   []netip.Prefix
	proxyTLS   *tls.Config
}

func (*Policy) String() string     { return "egress.Policy{credentials:redacted}" }
func (p *Policy) GoString() string { return p.String() }
func (Config) String() string      { return "egress.Config{credentials:redacted}" }
func (c Config) GoString() string  { return c.String() }

func New(config Config) (*Policy, error) {
	policy := &Policy{}
	if config.ProxyURL != "" {
		proxy, err := parseProxy(config.ProxyURL)
		if err != nil {
			return nil, err
		}
		policy.proxy = proxy
	}
	for _, entry := range config.Allowlist {
		if err := policy.addRule(entry); err != nil {
			return nil, err
		}
	}
	return policy, nil
}

func parseProxy(raw string) (*url.URL, error) {
	invalid := errors.New("Security.EgressProxy must be an http, https or socks5 URL with a valid host and optional credentials; paths, queries and fragments are not allowed")
	proxy, err := url.Parse(raw)
	if err != nil || proxy.Hostname() == "" || proxy.Opaque != "" || (proxy.Scheme != "http" && proxy.Scheme != "https" && proxy.Scheme != "socks5") {
		return nil, invalid
	}
	if (proxy.Path != "" && proxy.Path != "/") || proxy.RawQuery != "" || proxy.ForceQuery || proxy.Fragment != "" {
		return nil, invalid
	}
	if !validHost(proxy.Hostname()) {
		return nil, invalid
	}
	if port := proxy.Port(); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 {
			return nil, invalid
		}
	}
	if proxy.User != nil && proxy.Scheme == "socks5" {
		password, _ := proxy.User.Password()
		if len(proxy.User.Username()) == 0 || len(proxy.User.Username()) > 255 || len(password) == 0 || len(password) > 255 {
			return nil, invalid
		}
	}
	return proxy, nil
}

func (p *Policy) addRule(entry string) error {
	if prefix, err := netip.ParsePrefix(entry); err == nil {
		p.prefixes = append(p.prefixes, prefix.Masked())
		return nil
	}
	domain := strings.ToLower(strings.TrimSuffix(entry, "."))
	wildcard := strings.HasPrefix(domain, "*.")
	if wildcard {
		domain = strings.TrimPrefix(domain, "*.")
	}
	if !validDomain(domain) {
		return errors.New("Security.EgressAllowlist entries must be CIDRs, exact domains or *.domain rules")
	}
	if _, err := netip.ParseAddr(domain); err == nil {
		return errors.New("Security.EgressAllowlist IP addresses require a CIDR prefix")
	}
	if wildcard {
		p.subdomains = append(p.subdomains, "."+domain)
	} else {
		p.domains = append(p.domains, domain)
	}
	return nil
}

func validHost(host string) bool {
	if address, err := netip.ParseAddr(host); err == nil {
		return address.Zone() == ""
	}
	return validDomain(strings.TrimSuffix(strings.ToLower(host), "."))
}
func validDomain(domain string) bool {
	if len(domain) == 0 || len(domain) > 253 {
		return false
	}
	for _, label := range strings.Split(domain, ".") {
		if !validLabel(label) {
			return false
		}
	}
	return true
}
func validLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for _, ch := range label {
		if ch != '-' && (ch < 'a' || ch > 'z') && (ch < '0' || ch > '9') {
			return false
		}
	}
	return true
}

func (p *Policy) Restricted() bool {
	return p != nil && len(p.domains)+len(p.subdomains)+len(p.prefixes) > 0
}

// Check has no network side effects: proxy hosts never enter target matching.
func (p *Policy) Check(target *url.URL) error {
	if !p.Restricted() {
		return nil
	}
	if target == nil || !p.allowed(strings.ToLower(strings.TrimSuffix(target.Hostname(), "."))) {
		return errors.New("device baseURL is outside the global egress allowlist")
	}
	return nil
}

// CheckHost 校验非 HTTP 传输层（如 SQL TCP 连接）的目标主机名或 IP 是否符合全局出网白名单。
func (p *Policy) CheckHost(host string) error {
	if !p.Restricted() {
		return nil
	}
	clean := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if clean == "" || !p.allowed(clean) {
		return errors.New("device host is outside the global egress allowlist")
	}
	return nil
}

// DialContext 为数据库驱动（MySQL/Doris 9030、PostgreSQL 5432）提供受出网白名单与代理约束的 TCP 拨号器。
// 当部署配置了 HTTP/HTTPS 代理（不支持原始 TCP 数据库协议）时严格失败关闭，绝不绕过代理静默直连。
func (p *Policy) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if err := p.CheckHost(host); err != nil {
		return nil, err
	}
	baseDialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	if p == nil || p.proxy == nil {
		return baseDialer.DialContext(ctx, network, address)
	}
	if p.proxy.Scheme != "socks5" {
		return nil, errors.New("raw TCP database connections require a socks5 Security.EgressProxy")
	}
	dialer, err := xproxy.FromURL(p.proxy, baseDialer)
	if err != nil {
		return nil, errors.New("configure socks5 egress proxy failed")
	}
	if ctxDialer, ok := dialer.(xproxy.ContextDialer); ok {
		return ctxDialer.DialContext(ctx, network, address)
	}
	return dialer.Dial(network, address)
}
func (p *Policy) allowed(host string) bool {
	if address, err := netip.ParseAddr(host); err == nil {
		return p.allowedIP(address)
	}
	if !validDomain(host) {
		return false
	}
	for _, domain := range p.domains {
		if host == domain {
			return true
		}
	}
	for _, suffix := range p.subdomains {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return false
}
func (p *Policy) allowedIP(address netip.Addr) bool {
	if address.Zone() != "" {
		return false
	}
	address = address.Unmap()
	for _, prefix := range p.prefixes {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}

// Transport always disables environment proxies. Device TLS exceptions apply to
// the device only; HTTPS proxy certificates remain independently verified.
func (p *Policy) Transport(verifyDevice bool) *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: !verifyDevice} // Explicit device exception reported by executor.
	if p == nil || p.proxy == nil {
		return transport
	}
	transport.Proxy = http.ProxyURL(p.proxy)
	if p.proxy.Scheme == "https" {
		transport.DialTLSContext = p.dialProxyTLS
	}
	return transport
}
func (p *Policy) dialProxyTLS(ctx context.Context, network, address string) (net.Conn, error) {
	config := &tls.Config{MinVersion: tls.VersionTLS12}
	if p.proxyTLS != nil {
		config = p.proxyTLS.Clone()
	}
	dialer := &tls.Dialer{NetDialer: &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}, Config: config}
	return dialer.DialContext(ctx, network, address)
}

// Redactions includes decoded and wire-encoded credentials, since proxies may
// echo their authentication headers in a response body or an upstream error.
func (p *Policy) Redactions() []any {
	if p == nil || p.proxy == nil || p.proxy.User == nil {
		return nil
	}
	username := p.proxy.User.Username()
	password, _ := p.proxy.User.Password()
	wire := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	return []any{username, password, url.User(username).String(), strings.TrimPrefix(url.UserPassword("", password).String(), ":"), p.proxy.User.String(), p.proxy.String(), wire, "Basic " + wire}
}
