package pkgspec

import "strings"

// StorageVersion identifies the checksum and validation contract of sf_package.
// Both formats hash sorted filename + NUL + exact file bytes with SHA-256:
//
//	0: R3–R13e records (no version column); pre-D32 state time maps are valid.
//	1: new records; D32 state time rules apply, as for every new import.
//
// Stored packages are already flat. Never re-flatten, normalize, rehash into a
// new identity, or rewrite their bytes while restoring them.
const StorageVersion int64 = 1

// Restore verifies immutable bytes before compiling the recorded format. Legacy
// compatibility changes only the state-time validation rule, not path/schema,
// expression, secret, capability or other security validation.
func Restore(files map[string][]byte, expectedDigest string, version int64) (*Package, Report) {
	checked, report := checkedFiles(files)
	if len(report.Errors) > 0 {
		return nil, report
	}
	if len(checked) != len(files) {
		report.Errors = append(report.Errors, Issue{Code: "storage", Message: "stored package contains unrecognized files"})
		return nil, report
	}
	if version != 0 && version != StorageVersion {
		report.Errors = append(report.Errors, Issue{Code: "storage", Message: "unsupported stored package format"})
		return nil, report
	}
	if digest(files) != expectedDigest {
		report.Errors = append(report.Errors, Issue{Code: "integrity", Message: "stored package checksum mismatch"})
		return nil, report
	}
	for name := range checked {
		if strings.HasPrefix(name, "upstream/") {
			report.Errors = append(report.Errors, Issue{Code: "storage", Message: "stored package must contain flattened files"})
			return nil, report
		}
	}
	return decodePackage(checked, report, version == 0)
}
