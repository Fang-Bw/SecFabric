package auth

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTrustedProxyClientIPResolution(t *testing.T) {
	for _, tt := range []struct {
		name                  string
		trusted               []string
		peer, forwarded, want string
	}{
		{"default ignores forged header", nil, "192.0.2.1:42", "203.0.113.9", "192.0.2.1"},
		{"untrusted peer", []string{"10.0.0.0/8"}, "192.0.2.1:42", "203.0.113.9, 10.0.0.2", "192.0.2.1"},
		{"trusted chain", []string{"10.0.0.0/8"}, "10.0.0.1:42", "203.0.113.9, 10.1.2.3", "203.0.113.9"},
		{"nearest untrusted hop", []string{"10.0.0.0/8"}, "10.0.0.1:42", "203.0.113.9, 192.0.2.2, 10.1.2.3", "192.0.2.2"},
		{"invalid forwarded address", []string{"10.0.0.0/8"}, "10.0.0.1:42", "203.0.113.9, invalid, 10.1.2.3", "10.0.0.1"},
		{"invalid left fragment", []string{"10.0.0.0/8"}, "10.0.0.1:42", "unknown, 192.0.2.2", "10.0.0.1"},
		{"empty forwarded fragment", []string{"10.0.0.0/8"}, "10.0.0.1:42", "203.0.113.9, ", "10.0.0.1"},
		{"forwarded address cannot contain port", []string{"10.0.0.0/8"}, "10.0.0.1:42", "203.0.113.9:42", "10.0.0.1"},
		{"empty header", []string{"10.0.0.0/8"}, "10.0.0.1:42", "", "10.0.0.1"},
		{"all trusted", []string{"10.0.0.0/8"}, "10.0.0.1:42", "10.0.0.3, 10.0.0.2", "10.0.0.3"},
		{"ipv6 chain", []string{"2001:db8:1::/48"}, "[2001:db8:1::1]:42", "2001:db8:2::1, 2001:db8:1::2", "2001:db8:2::1"},
		{"ipv4 mapped peer", []string{"10.0.0.0/8"}, "[::ffff:10.0.0.1]:42", "::ffff:203.0.113.9", "203.0.113.9"},
		{"mapped proxy cidr", []string{"::ffff:10.0.0.0/104"}, "10.0.0.1:42", "203.0.113.9", "203.0.113.9"},
		{"ipv6 peer normalized", nil, "[2001:0db8:0001::1]:42", "192.0.2.1", "2001:db8:1::1"},
		{"unbracketed ipv6 peer", nil, "2001:db8::1", "", "2001:db8::1"},
		{"invalid peer", []string{"0.0.0.0/0"}, "invalid", "203.0.113.9", "unknown"},
		{"zones rejected", []string{"fe80::/10"}, "[fe80::1%lo0]:42", "203.0.113.9", "unknown"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			resolver, err := NewClientIPResolver(tt.trusted)
			require.NoError(t, err)
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tt.peer
			r.Header.Set("X-Forwarded-For", tt.forwarded)
			require.Equal(t, tt.want, resolver.IP(r))
		})
	}
	resolver, err := NewClientIPResolver([]string{"10.0.0.0/8"})
	require.NoError(t, err)
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:42"
	r.Header.Add("X-Forwarded-For", "203.0.113.9")
	r.Header.Add("X-Forwarded-For", "10.0.0.2")
	require.Equal(t, "203.0.113.9", resolver.IP(r), "multiple fields form one ordered chain")
}

func TestTrustedProxyInvalidCIDRsRejected(t *testing.T) {
	for _, value := range []string{"", "invalid", "192.0.2.1", "10.0.0.0/33", "::/129", "fe80::1%lo0/64", "::ffff:10.0.0.0/80"} {
		_, err := NewClientIPResolver([]string{value})
		require.Error(t, err, value)
	}
}
