package mock

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestOrderedRulesDeepSubsetAndExhaustion(t *testing.T) {
	twice := 2
	s := New([]pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "POST", Path: "/x", Query: map[string]any{"q": "v"}, Headers: map[string]any{"X-Key": "fake"}, Cookies: map[string]any{"s": "fake"}, BodyJSON: map[string]any{"nested": map[string]any{"n": 1}, "list": []any{map[string]any{"id": 1}}}}, Respond: pkgspec.MockResponse{Status: 201, Body: map[string]any{"first": true}}}, {Match: pkgspec.MockMatch{Method: "POST", Path: "/x"}, Times: &twice, Respond: pkgspec.MockResponse{Status: 202}}})
	defer s.Close()
	for i := 0; i < 3; i++ {
		req, err := http.NewRequest("POST", s.URL+"/x?q=v&extra=yes", strings.NewReader(`{"nested":{"n":1,"other":2},"list":[{"id":1,"name":"x"}]}`))
		require.NoError(t, err)
		req.Header.Set("X-Key", "fake")
		req.AddCookie(&http.Cookie{Name: "s", Value: "fake"})
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if i == 0 {
			require.Equal(t, 201, resp.StatusCode)
		} else {
			require.Equal(t, 202, resp.StatusCode)
		}
	}
	require.NoError(t, s.Verify())
	require.Len(t, s.Requests(), 3)
	resp, err := http.Get(s.URL + "/unmatched")
	require.NoError(t, err)
	resp.Body.Close()
	require.ErrorContains(t, s.Verify(), "GET /unmatched")
}
func TestUnusedAndUnlimitedRules(t *testing.T) {
	zero := 0
	s := New([]pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "GET", Path: "/a"}, Respond: pkgspec.MockResponse{Status: 200}}, {Match: pkgspec.MockMatch{Method: "GET", Path: "/b"}, Respond: pkgspec.MockResponse{Status: 200}, Times: &zero}})
	defer s.Close()
	require.ErrorContains(t, s.Verify(), "unused")
	for i := 0; i < 3; i++ {
		resp, err := http.Get(s.URL + "/b")
		require.NoError(t, err)
		resp.Body.Close()
	}
	resp, err := http.Get(s.URL + "/a")
	require.NoError(t, err)
	resp.Body.Close()
	require.NoError(t, s.Verify())
}

func TestHeaderPresenceMatcherRejectsMissingAndEmptyValues(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		want        int
	}{{"present", "dynamic-signature", 200}, {"missing", "", 501}} {
		t.Run(tc.name, func(t *testing.T) {
			s := New([]pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "GET", Path: "/signed", Headers: map[string]any{"X-Sign": map[string]any{"exists": true}}}, Respond: pkgspec.MockResponse{Status: 200}}})
			defer s.Close()
			req, err := http.NewRequest("GET", s.URL+"/signed", nil)
			require.NoError(t, err)
			if tc.value != "" {
				req.Header.Set("X-Sign", tc.value)
			}
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			resp.Body.Close()
			require.Equal(t, tc.want, resp.StatusCode)
		})
	}
}

func TestCloseReleasesOwnedOfflineConnectionWithoutTimeWait(t *testing.T) {
	s := New([]pkgspec.MockRule{{Match: pkgspec.MockMatch{Method: "GET", Path: "/fixture"}, Respond: pkgspec.MockResponse{Status: 200, Body: map[string]any{"ok": true}}}})
	defer s.Close()
	target, err := url.Parse(s.URL)
	require.NoError(t, err)
	connection, err := net.Dial("tcp", target.Host)
	require.NoError(t, err)
	defer connection.Close()
	_, err = fmt.Fprintf(connection, "GET /fixture HTTP/1.1\r\nHost: %s\r\n\r\n", target.Host)
	require.NoError(t, err)
	reader := bufio.NewReader(connection)
	response, err := http.ReadResponse(reader, nil)
	require.NoError(t, err)
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.JSONEq(t, `{"ok":true}`, string(body))
	require.NoError(t, response.Body.Close())
	require.NoError(t, s.Verify())
	s.Close()
	// A completed fixture can release its private socket immediately, instead of
	// consuming ephemeral ports across thousands of parallel package cases.
	_, err = reader.ReadByte()
	require.ErrorIs(t, err, syscall.ECONNRESET)
}
