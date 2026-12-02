package pkgtest_test

import (
	"context"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestMutationCasesExecuteRealMocks(t *testing.T) {
	for _, path := range []string{"../../packages/demo/demo-firewall", "../../packages/firewall/sangfor-af-v8-0-85", "../../packages/waf/chaitin-safeline-v1-0-0"} {
		t.Run(path, func(t *testing.T) {
			p, r := pkgspec.Load(path)
			require.Empty(t, r.Errors, r.String())
			result := pkgtest.Run(context.Background(), p, "")
			require.True(t, result.Success, "%+v", result)
			for _, c := range result.Cases {
				require.Equal(t, "PASS", c.Status, "%+v", c)
			}
		})
	}
}
