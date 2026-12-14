package oapi

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Error code publication is a bidirectional contract. Test fixtures, generated
// models, configuration variable names and diagnostic log categories are not codes.
func TestErrorCodeTableMatchesProduction(t *testing.T) {
	root := filepath.Join("..", "..")
	pattern := regexp.MustCompile(`\bSF_[A-Z][A-Z0-9_]*\b`)
	ignored := map[string]bool{"SF_CONFIG_": true, "SF_SECRET_": true, "SF_BOOTSTRAP_ADMIN_PASSWORD": true, "SF_META_DSN": true, "SF_EGRESS_PROXY": true, "SF_GUARD_": true, "SF_CHANGE_SCHEDULER": true, "SF_WEBHOOK_SCHEDULER": true, "SF_XDR_METADATA_DSN": true, "SF_XDR_METADATA_SNAPSHOT": true}
	codes := map[string]bool{}
	for _, directory := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, directory), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, ".gen.go") {
				return nil
			}
			data, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			for _, code := range pattern.FindAllString(string(data), -1) {
				if !ignored[code] && !strings.HasPrefix(code, "SF_MASTER_KEY") && !strings.HasPrefix(code, "SF_DEVICE_SECRET_") && !strings.HasPrefix(code, "SF_TEST_") {
					codes[code] = true
				}
			}
			return nil
		})
		require.NoError(t, err)
	}
	data, err := os.ReadFile(filepath.Join(root, "docs", "api", "error-codes.md"))
	require.NoError(t, err)
	table := map[string]bool{}
	rows := regexp.MustCompile("(?m)^\\| `(SF_[A-Z0-9_]+)` \\|")
	for _, match := range rows.FindAllStringSubmatch(string(data), -1) {
		table[match[1]] = true
	}
	require.Equal(t, codes, table, "Every emitted code needs one documented table row; remove stale rows")
}
