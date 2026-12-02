package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPackageUploadUsesProtectedMultipartContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-SF-CSRF") != "1" {
			w.WriteHeader(403)
			return
		}
		part, err := r.MultipartReader()
		require.NoError(t, err)
		file, err := part.NextPart()
		require.NoError(t, err)
		defer file.Close()
		require.Equal(t, "file", file.FormName())
		require.Equal(t, "package.sfpkg", file.FileName())
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	r := runtime{origin: server.URL, client: server.Client(), work: t.TempDir()}
	require.NoError(t, r.install(context.Background(), "../../packages/itsm/glpi-v11"))
}
