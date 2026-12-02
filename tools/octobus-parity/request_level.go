package main

import (
	"slices"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
)

// Reuse the complete semantic comparison after signature recomputation. Only
// output differences may remain; every ordered request, including login/setup,
// pagination and workflow steps, stays part of the verdict.
func requestEquivalent(c CaseResult) bool {
	if (c.Status != "passed" && c.Status != "different") || c.Error != "" || c.Reference == nil || c.SFP == nil || len(c.Reference.Requests) == 0 || len(c.Reference.Requests) != len(c.SFP.Requests) {
		return false
	}
	for _, difference := range c.Differences {
		if difference.Path != "/output" && !strings.HasPrefix(difference.Path, "/output/") {
			return false
		}
	}
	for _, proof := range c.SignatureProofs {
		if !proof.ReferenceValid || !proof.SFPValid {
			return false
		}
	}
	for _, rule := range c.AppliedRules {
		if rule.Type == "signature-recompute" && !slices.ContainsFunc(c.SignatureProofs, func(p SignatureProof) bool { return p.RuleID == rule.ID }) {
			return false
		}
	}
	return true
}

func assessRequests(p *pkgspec.Package, report *RunReport) {
	report.Coverage, report.AllMappedOperationsEqual = mappedCoverage(p, report.Cases)
	report.AllMappedRequestsEqual = len(report.Coverage) > 0
	for i := range report.Cases {
		report.Cases[i].RequestEqual = requestEquivalent(report.Cases[i])
	}
	for i := range report.Coverage {
		entry := &report.Coverage[i]
		count, equal := 0, true
		for _, c := range report.Cases {
			if c.Operation != entry.Operation && !slices.Contains(c.SetupOperations, entry.Operation) {
				continue
			}
			count++
			equal = equal && c.RequestEqual
		}
		entry.RequestEqual = count > 0 && equal
		report.AllMappedRequestsEqual = report.AllMappedRequestsEqual && entry.RequestEqual
	}
	report.Verification = "octobus-impl"
	if !report.ReferenceUnchanged {
		return
	}
	if report.AllMappedOperationsEqual {
		report.Verification = "octobus-parity"
	} else if report.AllMappedRequestsEqual {
		report.Verification = "octobus-request"
	}
}
