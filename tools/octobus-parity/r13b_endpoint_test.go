package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestReferenceEndpointFormatsAreExplicitAndLocal(t *testing.T) {
	for _, tc := range []struct {
		format, host string
		port         any
	}{
		{"", "https://127.0.0.1:45678", float64(443)},
		{"hostport", "127.0.0.1:45678", float64(443)},
		{"host-port", "127.0.0.1", float64(45678)},
	} {
		call := Call{}
		raw, err := json.Marshal(map[string]any{"endpointFormat": tc.format, "config": map[string]any{"host": "configured", "port": 443, "extra": "preserved"}})
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &call))
		got, err := referenceConfig(call, "https://127.0.0.1:45678")
		require.NoError(t, err)
		require.Equal(t, tc.host, got["host"])
		require.Equal(t, tc.port, got["port"])
		require.Equal(t, "preserved", got["extra"])
		require.Equal(t, "configured", call.Config["host"])
	}
	for _, address := range []string{"https://example.invalid:45678", "http://127.0.0.1:8080", "http://127.0.0.1:8081", "http://127.0.0.1:8082"} {
		_, err := referenceConfig(Call{}, address)
		require.Error(t, err)
	}
	var invalid Call
	require.NoError(t, json.Unmarshal([]byte(`{"endpointFormat":"unknown"}`), &invalid))
	_, err := referenceConfig(invalid, "http://127.0.0.1:45678")
	require.Error(t, err)
}

func TestTLSRecorderUsesRealHTTPSOnBothSides(t *testing.T) {
	var c Case
	require.NoError(t, json.Unmarshal([]byte(`{"name":"tls","upstreamTLS":true,"sfp":{"operation":"read","config":{"tls_verify":false}},"upstream":[{"method":"GET","path":"/data","status":200,"body":{"items":[]}}]}`), &c))
	p := &pkgspec.Package{Connector: pkgspec.Connector{HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}", TLSVerify: "${config.tls_verify}"}}, Operations: []pkgspec.Operation{{ID: "read", Kind: "readonly", Request: pkgspec.Request{Method: "GET", Path: "/data"}, Response: pkgspec.Response{Data: "resp.body"}}}}
	result := runCase(context.Background(), p, c, func(ctx context.Context, upstream string) (any, error) {
		require.Contains(t, upstream, "https://127.0.0.1:")
		client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
		defer client.CloseIdleConnections()
		response, err := client.Get(upstream + "/data")
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		var out any
		err = json.NewDecoder(response.Body).Decode(&out)
		return out, err
	})
	require.Empty(t, result.Error)
	require.Equal(t, "passed", result.Status)
}

func TestConnectRejectsThirdProtectedPortBeforeTransport(t *testing.T) {
	// Cancellation prevents dialing even when exercising the pre-fix validator.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := callConnect(ctx, "http://127.0.0.1:8082/never-send", map[string]any{})
	require.ErrorContains(t, err, "permitted loopback random port")
}

func TestConnectAndReferenceRejectAllProtectedPortSpellings(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // No transport can run, even against the implementation before the fix.
	for _, port := range []string{"8080", "8081", "8082", "8083", "08080", "08083"} {
		_, err := callConnect(ctx, "http://127.0.0.1:"+port+"/never-send", nil)
		require.ErrorContains(t, err, "permitted loopback random port")
		_, err = referenceConfig(Call{}, "http://127.0.0.1:"+port)
		require.ErrorContains(t, err, "reserved or invalid")
	}
}
