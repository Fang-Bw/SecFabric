package egress_test

import (
	"context"
	"net"
	"testing"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/stretchr/testify/require"
)

func TestPolicyDialContextEnforcesAllowlistAndProxyBoundary(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	go func() {
		for {
			conn, acceptErr := ln.Accept()
			if acceptErr != nil {
				return
			}
			_ = conn.Close()
		}
	}()

	deniedPolicy, err := egress.New(egress.Config{Allowlist: []string{"192.0.2.0/24", "*.doris.internal"}})
	require.NoError(t, err)
	_, err = deniedPolicy.DialContext(context.Background(), "tcp", ln.Addr().String())
	require.ErrorContains(t, err, "outside the global egress allowlist")
	require.NoError(t, deniedPolicy.CheckHost("fe-01.doris.internal"))
	require.Error(t, deniedPolicy.CheckHost("127.0.0.1"))

	allowedPolicy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.0/8"}})
	require.NoError(t, err)
	conn, err := allowedPolicy.DialContext(context.Background(), "tcp", ln.Addr().String())
	require.NoError(t, err)
	_ = conn.Close()

	// 配置了 HTTP 代理时，原始 TCP 数据库连接必须失败关闭，严禁绕过代理直连出网。
	httpProxyPolicy, err := egress.New(egress.Config{ProxyURL: "http://127.0.0.1:8888"})
	require.NoError(t, err)
	_, err = httpProxyPolicy.DialContext(context.Background(), "tcp", ln.Addr().String())
	require.ErrorContains(t, err, "socks5")
}
