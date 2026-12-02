package pkgspec

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOperationAuthenticationAndPaginationLocationSchema(t *testing.T) {
	for _, tc := range []struct {
		auth, location string
		valid          bool
	}{{"none", "body", true}, {"none", "query", true}, {"basic", "body", false}, {"session", "body", false}, {"none", "headers", false}} {
		t.Run(tc.auth+"-"+tc.location, func(t *testing.T) {
			files := validFiles()
			files["operations/main.yaml"] = strings.Replace(files["operations/main.yaml"], "  kind: readonly", "  auth: "+tc.auth+"\n  pagination: {type: page, in: "+tc.location+", pageSize: 10}\n  kind: readonly", 1)
			_, report := Load(writeFiles(t, files))
			if tc.valid {
				require.Empty(t, report.Errors, report.String())
			} else {
				require.NotEmpty(t, report.Errors)
			}
		})
	}
}
