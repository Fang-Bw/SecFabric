package mock_test

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/stretchr/testify/require"
)

func b2TopsecCustomInput() map[string]any {
	return map[string]any{"securityPolicy": "scope-a", "name": "same-name", "enable": "on", "level": "medium", "processPhase": "request_header", "actionType": "deny", "actionData": "", "logInfo": "keep-log", "variableName": "REQUEST_URI_RAW", "variableInput": "", "operator": "strEqual", "expression": "/private"}
}
func TestB2TopsecRound1CustomDefaultsAndRequiredFields(t *testing.T) {
	t.Run("native-add-defaults", func(t *testing.T) {
		e, d := b2TopsecDevice(t, b2TopsecIDs[4], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.NoError(t, r.ParseForm())
			for key, value := range map[string]string{"enable": "on", "level": "medium", "processPhase": "request_header", "action_type": "deny"} {
				require.Equal(t, value, r.Form.Get(key), key)
			}
			_, _ = io.WriteString(w, `{"result":true}`)
		}))
		input := b2TopsecCustomInput()
		for _, key := range []string{"enable", "level", "processPhase", "actionType"} {
			delete(input, key)
		}
		_, err := e.Invoke(context.Background(), d, "custom_policies.add", input)
		require.NoError(t, err)
	})
	for _, op := range []string{"custom_policies.add", "custom_policies.modify"} {
		t.Run(op, func(t *testing.T) {
			calls := 0
			e, d := b2TopsecDevice(t, b2TopsecIDs[4], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; _, _ = io.WriteString(w, `{"result":true}`) }))
			for _, field := range []string{"securityPolicy", "name", "variableName", "operator", "expression"} {
				input := b2TopsecCustomInput()
				delete(input, field)
				_, err := e.Invoke(context.Background(), d, op, input)
				require.Error(t, err, field)
				input = b2TopsecCustomInput()
				input[field] = ""
				_, err = e.Invoke(context.Background(), d, op, input)
				require.Error(t, err, field)
			}
			if op == "custom_policies.modify" {
				for field := range b2TopsecCustomInput() {
					input := b2TopsecCustomInput()
					delete(input, field)
					_, err := e.Invoke(context.Background(), d, op, input)
					require.Error(t, err, field)
				}
			}
			require.Zero(t, calls)
		})
	}
}
func TestB2TopsecRound1PerIPMembership(t *testing.T) {
	fields := []string{"success", "successList", "success_ip", "success_ips", "successIPs", "successIpList", "succeed", "succeeded"}
	for _, field := range fields {
		for _, tc := range []struct {
			name  string
			value any
			ok    bool
		}{
			{"wrong-ip", []string{"192.0.2.52"}, false}, {"empty", []string{}, false}, {"matching", []string{"192.0.2.51"}, true},
			{"ip-object", []map[string]string{{"ip": "192.0.2.51"}}, true}, {"ipaddr-object", []map[string]string{{"ipaddr": "192.0.2.51"}}, true}, {"address-object", []map[string]string{{"address": "192.0.2.51"}}, true}, {"unknown-shape", map[string]string{"unexpected": "192.0.2.51"}, false},
			{"conflicting-object-fields", []map[string]string{{"ip": "192.0.2.52", "address": "192.0.2.51"}}, false},
		} {
			t.Run(field+"/"+tc.name, func(t *testing.T) {
				e, d := b2TopsecDevice(t, b2TopsecIDs[2], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					_ = json.NewEncoder(w).Encode(map[string]any{"result": true, "data": map[string]any{field: tc.value}})
				}))
				for _, op := range []string{"blacklist.add", "blacklist.delete"} {
					_, err := e.Invoke(context.Background(), d, op, map[string]any{"ip": "192.0.2.51"})
					if tc.ok {
						require.NoError(t, err)
					} else {
						require.Error(t, err)
					}
				}
			})
		}
	}
}

type b2TopsecSession struct {
	t        *testing.T
	e        *executor.Executor
	d        executor.Device
	sequence int
}

func b2TopsecNativeSession(t *testing.T, id string) *b2TopsecSession {
	t.Helper()
	h, err := mock.New(id, mock.Options{Credential: "fake-topsec-pass"})
	require.NoError(t, err)
	e, d := b2TopsecDevice(t, id, h)
	d.Secret["session_secret"] = "fake-topsec-pass-session"
	d.Secret["cookie"] = "SESSID=fake-topsec-pass-sid"
	d.Secret["user_mark"] = "demo"
	return &b2TopsecSession{t: t, e: e, d: d}
}
func (s *b2TopsecSession) call(op string, input map[string]any) map[string]any {
	s.t.Helper()
	s.d.Secret["session_token"] = fmt.Sprintf("fake-topsec-pass-token-%d", s.sequence)
	out, err := s.e.Invoke(context.Background(), s.d, op, input)
	require.NoError(s.t, err, op)
	s.sequence++
	raw, err := json.Marshal(out.Data)
	require.NoError(s.t, err)
	var result map[string]any
	require.NoError(s.t, json.Unmarshal(raw, &result))
	return result
}
func b2TopsecOneRow(t *testing.T, data map[string]any) map[string]any {
	t.Helper()
	rows, ok := data["rows"].([]any)
	require.True(t, ok)
	require.Len(t, rows, 1)
	return rows[0].(map[string]any)
}
func TestB2TopsecRound1WAF262StateIsolation(t *testing.T) {
	s := b2TopsecNativeSession(t, b2TopsecIDs[4])
	name := map[string]any{"name": "same-name"}
	s.call("ip_groups.add_black", map[string]any{"name": "same-name", "ip": "192.0.2.51"})
	server := map[string]any{"name": "same-name", "enable": "on", "trafficLog": "off", "mode": "enable", "securityPolicy": "scope-a", "ipGroup": "same-name", "serverEnvironment": "test-env"}
	s.call("server_policies.add", server)
	server["enable"] = "off"
	s.call("server_policies.modify", server)
	require.Equal(t, "off", b2TopsecOneRow(t, s.call("server_policies.show", nil))["enable"])
	require.Equal(t, "192.0.2.51/32,black", b2TopsecOneRow(t, s.call("ip_groups.show", nil))["address"])
	custom := b2TopsecCustomInput()
	s.call("custom_policies.add", custom)
	custom["enable"] = "off"
	s.call("custom_policies.modify", custom)
	row := b2TopsecOneRow(t, s.call("custom_policies.show", map[string]any{"securityPolicy": "scope-a"}))
	require.Equal(t, "off", row["enable"])
	customB := maps.Clone(custom)
	customB["securityPolicy"] = "scope-b"
	customB["enable"] = "on"
	s.call("custom_policies.add", customB)
	require.Equal(t, "on", b2TopsecOneRow(t, s.call("custom_policies.show", map[string]any{"securityPolicy": "scope-b"}))["enable"])
	s.call("custom_policies.delete", map[string]any{"securityPolicy": "scope-a", "name": "same-name"})
	require.Empty(t, s.call("custom_policies.show", map[string]any{"securityPolicy": "scope-a"})["rows"])
	b2TopsecOneRow(t, s.call("custom_policies.show", map[string]any{"securityPolicy": "scope-b"}))
	s.call("server_policies.delete", name)
	require.Empty(t, s.call("server_policies.show", nil)["rows"])
	b2TopsecOneRow(t, s.call("ip_groups.show", nil))
	s.call("ip_groups.delete", name)
	require.Empty(t, s.call("ip_groups.show", nil)["rows"])
}
func TestB2TopsecRound1WAF2294StatusAndScope(t *testing.T) {
	s := b2TopsecNativeSession(t, b2TopsecIDs[3])
	s.call("blacklist.add", map[string]any{"name": "same-name", "ip_addresses": []any{"192.0.2.51"}})
	policy := map[string]any{"security_policy": "scope-a", "name": "same-name", "url": "/private", "log_message": "keep-log"}
	s.call("url.add", policy)
	before := b2TopsecOneRow(t, s.call("url.list", map[string]any{"security_policy": "scope-a"}))
	s.call("url.status", map[string]any{"security_policy": "scope-a", "name": "same-name", "enable": "off"})
	after := b2TopsecOneRow(t, s.call("url.list", map[string]any{"security_policy": "scope-a"}))
	require.Equal(t, "off", after["enable"])
	require.Equal(t, before["condition"], after["condition"])
	require.Equal(t, "keep-log", after["log-message"])
	require.Equal(t, before["action"], after["action"])
	policy["security_policy"] = "scope-b"
	s.call("url.add", policy)
	s.call("url.delete", map[string]any{"security_policy": "scope-a", "name": "same-name"})
	require.Empty(t, s.call("url.list", map[string]any{"security_policy": "scope-a"})["rows"])
	b2TopsecOneRow(t, s.call("url.list", map[string]any{"security_policy": "scope-b"}))
	require.Equal(t, "192.0.2.51", b2TopsecOneRow(t, s.call("blacklist.list", nil))["address"])
}
func TestB2TopsecRound1WAFUnknownRoutesReject(t *testing.T) {
	for _, id := range b2TopsecIDs[3:] {
		t.Run(id, func(t *testing.T) {
			h, err := mock.New(id, mock.Options{Credential: "fake-topsec-pass"})
			require.NoError(t, err)
			for _, path := range []string{"/unknown", "/api/v1/ip_group_add"} {
				r := httptest.NewRequest("POST", path, strings.NewReader(`{"token":"fake-topsec-pass-reusable","commands":[{"unknown_command":{"name":"unexpected"}}]}`))
				r.Header.Set("Cookie", "PHPSESSID=fake-topsec-pass-sid")
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				require.GreaterOrEqual(t, w.Code, 400)
			}
		})
	}
}

func TestB2TopsecRound1WAFMissingModifyFails(t *testing.T) {
	for _, tc := range []struct {
		id, op string
		input  map[string]any
	}{
		{b2TopsecIDs[4], "custom_policies.modify", b2TopsecCustomInput()},
		{b2TopsecIDs[3], "url.status", map[string]any{"security_policy": "scope-a", "name": "missing", "enable": "off"}},
	} {
		t.Run(tc.op, func(t *testing.T) {
			s := b2TopsecNativeSession(t, tc.id)
			s.d.Secret["session_token"] = "fake-topsec-pass-token-0"
			_, err := s.e.Invoke(context.Background(), s.d, tc.op, tc.input)
			require.Error(t, err)
		})
	}
}
func TestB2TopsecRound1WAFAuthenticatedRouteContract(t *testing.T) {
	for _, tc := range []struct{ method, path, command string }{
		{"GET", "/unknown", "waf_ip_group_show"},
		{"POST", "/home/default/show/", "waf_ip_group_show"},
		{"GET", "/home/default/show/", "unrecognized_command"},
	} {
		t.Run(tc.method+tc.path+tc.command, func(t *testing.T) {
			h, err := mock.New(b2TopsecIDs[4], mock.Options{Credential: "fake-topsec-pass"})
			require.NoError(t, err)
			message := "fake-topsec-pass-sessionfake-topsec-pass-token-0" + tc.path + `[{"` + tc.command + `":""}]`
			sum := md5.Sum([]byte(message))
			q := url.Values{"userMark": {"demo"}, "token": {"fake-topsec-pass-token-0"}, "codeRun": {hex.EncodeToString(sum[:])}, "errorMode": {"1"}, "commands[0][" + tc.command + "]": {""}}
			r := httptest.NewRequest(tc.method, tc.path+"?"+q.Encode(), nil)
			r.Header.Set("Cookie", "SESSID=fake-topsec-pass-sid")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			require.GreaterOrEqual(t, w.Code, 400)
		})
	}
	h, err := mock.New(b2TopsecIDs[3], mock.Options{Credential: "fake-topsec-pass"})
	require.NoError(t, err)
	for _, tc := range []struct{ method, path string }{{"POST", "/unknown"}, {"POST", "/api/v1/ip_group_delete"}, {"GET", "/api/v1/ip_group_show"}} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"token":"fake-topsec-pass-reusable","commands":[{"waf_ip_group_show":{}}]}`))
		r.Header.Set("Cookie", "PHPSESSID=fake-topsec-pass-sid")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		require.GreaterOrEqual(t, w.Code, 400)
	}
}
