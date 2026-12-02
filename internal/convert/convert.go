// Package convert is the common, offline-validated boundary for SFP converters.
package convert

import (
	"context"
	"fmt"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
)

type Source struct {
	Path  string
	URL   string
	Data  []byte
	Token string
}

type Options struct {
	Name, Vendor, Product, Version, ProductVersions string
	Capset, Service                                 string
	Force                                           bool
}

type Converter interface {
	Name() string
	Convert(context.Context, Source, Options) (*pkgspec.Package, *Report, error)
}

type Result struct {
	Package *pkgspec.Package
	Report  *Report
}

const (
	Converted      = "converted"
	GeneratedCase  = "generated-case"
	NeedsManual    = "needs-manual"
	Unsupported    = "unsupported"
	Auth           = "auth"
	Path           = "path"
	Schema         = "schema"
	Body           = "body"
	Response       = "response"
	PluginRequired = "plugin-required"
	ConverterGap   = "converter-gap"
	ProtocolGap    = "protocol-gap"
	Other          = "other"
)

type Entry struct {
	Source    string `json:"source"`
	Operation string `json:"operation,omitempty"`
	Status    string `json:"status"`
	Category  string `json:"category,omitempty"`
	Reason    string `json:"reason,omitempty"`
	GapType   string `json:"gapType,omitempty"`
	// Notes describe ancillary gaps and never increase the source-operation denominator.
	Note bool `json:"note,omitempty"`
}

type Summary struct {
	SourceEntries  int            `json:"sourceEntries"`
	Converted      int            `json:"converted"`
	GeneratedCases int            `json:"generatedCases"`
	NeedsManual    int            `json:"needsManual"`
	Unsupported    int            `json:"unsupported"`
	Coverage       float64        `json:"coverage"`
	Gaps           map[string]int `json:"gaps"`
}

type Report struct {
	SourceRefs        []string `json:"sourceRefs,omitempty"`
	DatasetCandidates []string `json:"datasetCandidates,omitempty"`
	Converter         string   `json:"converter"`
	Source            string   `json:"source"`
	PathSource        string   `json:"pathSource,omitempty"`
	AuthStatus        string   `json:"authStatus,omitempty"`
	Auth              string   `json:"auth"`
	Entries           []Entry  `json:"entries"`
	Warnings          []string `json:"warnings"`
	Summary           Summary  `json:"summary"`
}

func (r *Report) Recount() {
	r.Summary = Summary{Gaps: map[string]int{Auth: 0, Path: 0, Schema: 0, Body: 0, Response: 0, PluginRequired: 0, Other: 0, ConverterGap: 0, ProtocolGap: 0}}
	for _, e := range r.Entries {
		r.count(e)
	}
	if r.Summary.SourceEntries > 0 {
		r.Summary.Coverage = 100 * float64(r.Summary.Converted) / float64(r.Summary.SourceEntries)
	}
}

func (r *Report) count(e Entry) {
	if e.Status == GeneratedCase {
		r.Summary.GeneratedCases++
		return
	}
	if e.Status == NeedsManual || e.Status == Unsupported {
		r.Summary.Gaps[e.Category]++
		if e.GapType != "" && e.GapType != e.Category {
			r.Summary.Gaps[e.GapType]++
		}
	}
	if e.Note {
		return
	}
	r.Summary.SourceEntries++
	switch e.Status {
	case Converted:
		r.Summary.Converted++
	case NeedsManual:
		r.Summary.NeedsManual++
	case Unsupported:
		r.Summary.Unsupported++
	}
}

const TargetNotice = "Mutation capabilities require explicit x-sf-target annotations (D16). Converted operations alone do not enable governed responses; review and annotate capability targets before adding bindings. Target kinds are never inferred from parameter names."

const GeneratedNotice = "生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics."

func (r *Report) Markdown() string {
	r.Recount()
	var b strings.Builder
	fmt.Fprintf(&b, "# Conversion report\n\nConverter: %s\n\nSource operations: %d; converted: %d; coverage: %.2f%%; generated cases: %d.\n\n%s\n\n", r.Converter, r.Summary.SourceEntries, r.Summary.Converted, r.Summary.Coverage, r.Summary.GeneratedCases, GeneratedNotice)
	if r.PathSource != "" {
		fmt.Fprintf(&b, "Path source: %s; authentication: %s (%s).\n\n", r.PathSource, r.Auth, r.AuthStatus)
	}
	for _, warning := range r.Warnings {
		fmt.Fprintf(&b, "- %s\n", escapeCell(warning))
	}
	b.WriteString("\n| Source | Operation | Status | Category | Gap type | Reason |\n| --- | --- | --- | --- | --- | --- |\n")
	for _, e := range r.Entries {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", escapeCell(e.Source), escapeCell(e.Operation), e.Status, e.Category, e.GapType, escapeCell(e.Reason))
	}
	if len(r.DatasetCandidates) > 0 {
		b.WriteString("\n## Readonly dataset candidates — mapping required\n\n")
		for _, id := range r.DatasetCandidates {
			fmt.Fprintf(&b, "- `%s`: add datasets.yaml mapping and offline row assertions.\n", escapeCell(id))
		}
	}
	return b.String()
}

func escapeCell(v string) string {
	return strings.NewReplacer("|", "\\|", "\n", " ", "\r", " ").Replace(v)
}

func NewPackage(name, vendor, product, from, ref string) *pkgspec.Package {
	return &pkgspec.Package{
		APIVersion: "secfabric.io/v1", Kind: "Package", Spec: pkgspec.PackageSpec{Engine: ">=0.1.0"},
		Metadata:  pkgspec.Metadata{Name: name, Version: "1.0.0", Vendor: vendor, Product: product, DisplayName: pkgspec.Localized{"zh": name, "en": name}, Description: pkgspec.Localized{"zh": "自动转换包；需人工复核", "en": "Converted package; human review required"}, DeviceTypes: []string{"other"}, License: "NOASSERTION", Redistributable: false, Source: pkgspec.Source{Kind: "converted", From: from, Ref: ref, UpstreamLicense: "NOASSERTION"}, Maintainers: []pkgspec.Maintainer{{Name: "secfabric"}}},
		Connector: pkgspec.Connector{Transport: "http", HTTP: pkgspec.HTTP{BaseURL: "${config.base_url}", TLSVerify: true, Timeout: "30s", RateLimit: pkgspec.RateLimit{RPS: 5, Burst: 10}, MaxConcurrency: 4, MaxResponseBytes: "20MiB", Headers: map[string]any{"Accept": "application/json"}}, Auth: pkgspec.Auth{Type: "none"}, Credentials: pkgspec.Schema{"type": "object", "required": []string{"base_url"}, "properties": map[string]any{"base_url": pkgspec.Schema{"type": "string", "format": "uri", "x-sf-input": "url"}}}},
		Files:     map[string][]byte{"LICENSE": []byte("NOASSERTION: no upstream license is inferred. Local review is required before redistribution.\n"), "README.md": []byte(GeneratedNotice + "\n"), "NOTICE": []byte("Converted by secfabric; source license must be reviewed before redistribution.\n")},
	}
}
