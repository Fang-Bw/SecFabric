package auth

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// ClientIPResolver only accepts forwarding metadata from explicitly trusted peers.
// An empty allowlist is the safe default for directly exposed deployments.
type ClientIPResolver struct{ trusted []netip.Prefix }

func NewClientIPResolver(cidrs []string) (*ClientIPResolver, error) {
	resolver := &ClientIPResolver{}
	for _, cidr := range cidrs {
		prefix, err := trustedProxyPrefix(cidr)
		if err != nil {
			return nil, err
		}
		resolver.trusted = append(resolver.trusted, prefix.Masked())
	}
	return resolver, nil
}

func trustedProxyPrefix(cidr string) (netip.Prefix, error) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil {
		return netip.Prefix{}, errors.New("Security.TrustedProxies must contain valid IP CIDRs")
	}
	if !prefix.Addr().Is4In6() {
		return prefix, nil
	}
	if prefix.Bits() < 96 {
		return netip.Prefix{}, errors.New("Security.TrustedProxies mapped IPv4 CIDRs must have at least 96 prefix bits")
	}
	return netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96), nil
}

func (p *ClientIPResolver) IP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil || addr.Zone() != "" {
		return "unknown"
	}
	addr = addr.Unmap()
	if p == nil || !p.contains(addr) {
		return addr.String()
	}
	chain, valid := forwardedChain(r.Header.Values("X-Forwarded-For"))
	if !valid {
		return addr.String()
	}
	source := addr
	for i := len(chain) - 1; i >= 0 && p.contains(source); i-- {
		source = chain[i]
	}
	return source.String()
}

func (p *ClientIPResolver) contains(addr netip.Addr) bool {
	for _, prefix := range p.trusted {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// A malformed chain is ignored as a whole: skipping a bad hop would invent trust.
func forwardedChain(values []string) ([]netip.Addr, bool) {
	if len(values) == 0 {
		return nil, false
	}
	var chain []netip.Addr
	for _, raw := range strings.Split(strings.Join(values, ","), ",") {
		addr, err := netip.ParseAddr(strings.TrimSpace(raw))
		if err != nil || addr.Zone() != "" {
			return nil, false
		}
		chain = append(chain, addr.Unmap())
	}
	return chain, true
}
