package convert

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadSourceBoundsRedirectsAndRedactsFailures(t *testing.T) {
	secret := "fake-source-secret"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer "+secret, r.Header.Get("Authorization"))
		http.Error(w, secret, http.StatusForbidden)
	}))
	defer server.Close()
	_, err := ReadSource(context.Background(), Source{URL: server.URL + "?token=" + secret, Token: secret})
	require.ErrorContains(t, err, "403")
	require.NotContains(t, err.Error(), secret)
	require.NotContains(t, SourceRef(Source{URL: server.URL + "?token=" + secret}), secret)
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("redirect followed") }))
	defer destination.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, destination.URL, http.StatusFound) }))
	defer redirect.Close()
	_, err = ReadSource(context.Background(), Source{URL: redirect.URL, Token: secret})
	require.Error(t, err)
	_, err = ReadSource(context.Background(), Source{Data: []byte(strings.Repeat("x", int(MaxSourceBytes)+1))})
	require.ErrorContains(t, err, "size limit")
}
