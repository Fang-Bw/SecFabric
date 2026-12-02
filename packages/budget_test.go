package packages

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCatalogBudgetScalesWithPackagesAndRejectsOversizedPackage(t *testing.T) {
	s := BudgetStats{Total: AveragePackageBudget*2 + CatalogBudgetAllowance, Packages: map[string]int{"a/one": AveragePackageBudget, "b/two": AveragePackageBudget}}
	require.NoError(t, s.Check())
	s.Total++
	require.ErrorContains(t, s.Check(), "total")
	s.Packages["c/three"] = 1
	require.NoError(t, s.Check())
	s.Packages["a/one"] = SinglePackageBudget + 1
	require.ErrorContains(t, s.Check(), "a/one")
	actual, err := CompressedBudget(archive)
	require.NoError(t, err)
	require.NoError(t, actual.Check())
	t.Logf("catalog: total=%d packages=%d budget=%d single=%d", actual.Total, len(actual.Packages), actual.Limit(), SinglePackageBudget)
}
