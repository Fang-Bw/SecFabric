package packages

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
)

// D31 budgets: total archive bytes include ZIP metadata; single-package bytes
// count compressed file payloads. Changes require an explicit round report.
const (
	AveragePackageBudget   = 40 * 1024
	CatalogBudgetAllowance = 64 * 1024
	SinglePackageBudget    = 128 * 1024
)

type BudgetStats struct {
	Total    int
	Packages map[string]int
}

func (s BudgetStats) Limit() int {
	return AveragePackageBudget*len(s.Packages) + CatalogBudgetAllowance
}
func (s BudgetStats) Check() error {
	for name, size := range s.Packages {
		if size > SinglePackageBudget {
			return fmt.Errorf("catalog package %s: compressed bytes %d exceed single-package budget %d", name, size, SinglePackageBudget)
		}
	}
	if s.Total > s.Limit() {
		return fmt.Errorf("catalog total %d exceeds %d (%d packages × %d + %d)", s.Total, s.Limit(), len(s.Packages), AveragePackageBudget, CatalogBudgetAllowance)
	}
	return nil
}

func CompressedBudget(data []byte) (BudgetStats, error) {
	s := BudgetStats{Total: len(data), Packages: map[string]int{}}
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return s, err
	}
	for _, file := range r.File {
		if strings.Count(file.Name, "/") == 2 && strings.HasSuffix(file.Name, "/package.yaml") {
			s.Packages[strings.TrimSuffix(file.Name, "/package.yaml")] = 0
		}
	}
	for _, file := range r.File {
		parts := strings.SplitN(file.Name, "/", 3)
		if len(parts) != 3 {
			return s, fmt.Errorf("invalid catalog entry")
		}
		root := parts[0] + "/" + parts[1]
		if _, ok := s.Packages[root]; !ok {
			return s, fmt.Errorf("catalog entry without package manifest")
		}
		s.Packages[root] += int(file.CompressedSize64)
	}
	return s, s.Check()
}
