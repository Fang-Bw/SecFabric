package protocol

import (
	"github.com/stretchr/testify/require"
	"io"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAuthenticationStylesRejectMissingAndPreserveBody(t *testing.T) {
	for _, style := range []string{"apikey-header", "apikey-query", "basic", "login-token", "cookie-session", "hmac", "jsonrpc-token"} {
		t.Run(style, func(t *testing.T) {
			a := Auth{Style: style, Credential: "fake-protocol-key", Username: "demo"}
			r := httptest.NewRequest("POST", "/records?limit=2", strings.NewReader(`{"method":"query","auth":"wrong"}`))
			require.False(t, a.Authorized(r))
			switch style {
			case "apikey-header":
				r.Header.Set("X-API-Key", a.Credential)
			case "apikey-query":
				q := r.URL.Query()
				q.Set("api_key", a.Credential)
				r.URL.RawQuery = q.Encode()
			case "basic":
				r.SetBasicAuth("demo", a.Credential)
			case "login-token":
				r.Header.Set("Authorization", "Bearer "+Token(a.Credential))
			case "cookie-session":
				r.Header.Set("Cookie", "SESSIONID="+Token(a.Credential))
			case "hmac":
				r.Header.Set("X-Signature", Signature(a.Credential, r.URL.Path+"?"+r.URL.RawQuery))
			case "jsonrpc-token":
				r = httptest.NewRequest("POST", "/rpc", strings.NewReader(`{"method":"query","auth":"`+Token(a.Credential)+`"}`))
			}
			require.True(t, a.Authorized(r))
			if style == "jsonrpc-token" {
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.Contains(t, string(body), `"method":"query"`)
			}
			a.Credential = ""
			require.False(t, a.Authorized(r))
		})
	}
}
func TestPaginationStylesBoundariesAndContinuations(t *testing.T) {
	for style, query := range map[string]string{"page/size": "page=2&size=2", "offset/limit": "offset=2&limit=2", "cursor": "cursor=2&limit=2", "search_after": "search_after=2&limit=2"} {
		q, _ := url.ParseQuery(query)
		p := Paginate(5, q, style)
		require.Equal(t, 2, p.Start)
		require.Equal(t, 4, p.End)
		require.Equal(t, "4", p.Next)
	}
	for _, query := range []string{"page=9223372036854775807&size=1000", "page=-1&size=-1", "page=1&size=9223372036854775807"} {
		q, _ := url.ParseQuery(query)
		p := Paginate(5, q, "page/size")
		require.GreaterOrEqual(t, p.Start, 0)
		require.LessOrEqual(t, p.End, 5)
		require.LessOrEqual(t, p.Start, p.End)
	}
}
