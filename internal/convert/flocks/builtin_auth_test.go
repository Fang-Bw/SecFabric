package flocks

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type builtinVectors struct {
	Query []struct {
		Plugin, Key, Secret string
		Expected            map[string]string
	}
	SIP struct {
		Username, Password, Desc, Auth string
		Rand                           int64
	}
	Qingteng []struct {
		Query           map[string]any
		Body, Get, Post string
	}
	XDR []struct {
		Body, Query string
		Headers     map[string]string
	}
}

func loadBuiltinVectors(t *testing.T) builtinVectors {
	t.Helper()
	b, err := os.ReadFile("../../../testdata/flocks-builtin-auth-vectors.json")
	require.NoError(t, err)
	var v builtinVectors
	require.NoError(t, json.Unmarshal(b, &v))
	return v
}
func convertedBuiltin(t *testing.T, plugin string) *pkgspec.Package {
	t.Helper()
	p, _, err := (Converter{}).Convert(context.Background(), conv.Source{Path: filepath.Join(referenceDir(t, true), plugin)}, conv.Options{})
	require.NoError(t, err)
	return p
}
func TestBuiltinSignedQueryMatchesIndependentWireVectors(t *testing.T) {
	for _, v := range loadBuiltinVectors(t).Query {
		t.Run(v.Plugin+v.Key, func(t *testing.T) {
			plugin := map[string]string{"tdp": "tdp_v3_3_10", "onesec": "onesec_v2_8_2", "onesig": "onesig_v2_5_3"}[v.Plugin]
			p := convertedBuiltin(t, plugin)
			// Synthetic boundary request reuses the finalized converted authentication.
			op := p.Operations[0]
			op.Input = pkgspec.Schema{"type": "object"}
			op.Request = pkgspec.Request{Method: "GET", Path: "/fixture", Query: map[string]any{"$expr": "input.query"}}
			op.Auth = ""
			e := endpoint{Method: "GET", Path: "/fixture", Query: true}
			builtinOperation(p, &op, e, strings.ReplaceAll(plugin, "_", "-"))
			p.Operations = []pkgspec.Operation{op}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for k, want := range v.Expected {
					assert.Equal(t, want, r.URL.Query().Get(k), k)
				}
				assert.Equal(t, "wire value", r.URL.Query().Get("filter"))
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{}`)
			}))
			defer server.Close()
			_, err := authExecutor(t).Invoke(context.Background(), executor.Device{ID: "signed-query", PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true}, Secret: map[string]any{"api_key": v.Key, "secret": v.Secret, "signing_secret": v.Secret}}, op.ID, map[string]any{"query": map[string]any{"filter": "wire value", "sign": "must-be-overridden", "auth_timestamp": "must-be-overridden"}})
			require.NoError(t, err)
		})
	}
}
func TestBuiltinSessionSignaturesMatchIndependentWireVectors(t *testing.T) {
	v := loadBuiltinVectors(t)
	for _, plugin := range []string{"qingteng_v3_4_1_66", "sangfor_sip_v92"} {
		t.Run(plugin, func(t *testing.T) {
			p := convertedBuiltin(t, plugin)
			op := p.Operations[0]
			op.Input = pkgspec.Schema{"type": "object"}
			op.Request = pkgspec.Request{Method: "GET", Path: "/fixture", Query: map[string]any{"$expr": "input.query"}}
			p.Operations = []pkgspec.Operation{op}
			if strings.HasPrefix(plugin, "sangfor") {
				builtinOperation(p, &p.Operations[0], endpoint{Method: "GET", Path: "/fixture", Query: true}, "sangfor-sip-v92")
			}
			reads, logins := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == "POST" {
					logins++
					if strings.HasPrefix(plugin, "sangfor") {
						var body map[string]any
						assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
						assert.Equal(t, v.SIP.Auth, body["auth"])
						assert.Equal(t, v.SIP.Desc, body["desc"])
						_, _ = io.WriteString(w, `{"code":0,"data":{"token":"fake-session-token"}}`)
					} else {
						_, _ = io.WriteString(w, `{"code":0,"data":{"signKey":"fake-sign-key","jwt":"fake-session-token","comId":"fake-com-id"}}`)
					}
					return
				}
				reads++
				if strings.HasPrefix(plugin, "qingteng") {
					assert.Equal(t, v.Qingteng[1].Get, r.Header.Get("sign"))
					assert.Equal(t, "Bearer fake-session-token", r.Header.Get("Authorization"))
				} else {
					assert.Equal(t, "fake-session-token", r.URL.Query().Get("token"))
				}
				_, _ = io.WriteString(w, `{}`)
			}))
			defer server.Close()
			_, err := authExecutor(t).Invoke(context.Background(), executor.Device{ID: plugin, PackageRef: p, Config: map[string]any{"base_url": server.URL, "tls_verify": true, "username": v.SIP.Username, "platform_name": "fake-platform"}, Secret: map[string]any{"password": v.SIP.Password}}, op.ID, map[string]any{"query": v.Qingteng[1].Query})
			require.NoError(t, err)
			require.Equal(t, 1, reads)
			require.Equal(t, 1, logins)
		})
	}
}
func TestBuiltinXDRSignatureMatchesPinnedPureFunction(t *testing.T) {
	p := convertedBuiltin(t, "sangfor_xdr_v2_2")
	engine := expr.New(expr.Options{Now: func() time.Time { return time.Unix(1700000000, 0) }})
	for _, v := range loadBuiltinVectors(t).XDR {
		temporary := map[string]any{}
		vars := map[string]any{"secret": map[string]any{"secret_key": "fake-secret"}, "config": map[string]any{"access_key": "fake-key"}, "vars": temporary, "request": map[string]any{"method": "POST", "host": "fixture.invalid:8443", "path": "/api/xdr/v1/alerts/list", "query": v.Query, "bodyText": v.Body}}
		for _, variable := range p.Connector.Auth.Sign.Vars {
			program, err := engine.Compile(expr.Signature, variable.Expr)
			require.NoError(t, err)
			temporary[variable.Name], err = program.Eval(context.Background(), vars)
			require.NoError(t, err)
		}
		headers, err := engine.Value(expr.Signature, p.Connector.Auth.Sign.Headers, false)
		require.NoError(t, err)
		actual, err := headers.Eval(context.Background(), vars)
		require.NoError(t, err)
		for key, want := range v.Headers {
			if key != "content-type" {
				require.Equal(t, want, actual.(map[string]any)[key], key)
			}
		}
	}
}
