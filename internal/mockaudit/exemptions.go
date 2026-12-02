package mockaudit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"unicode"

	"sigs.k8s.io/yaml"
	yamlstream "sigs.k8s.io/yaml/goyaml.v2"
)

const ExemptionsPath = "docs/catalog/mock-coverage-exemptions.yaml"

// Exemption identifies one observed limitation, never a package-wide waiver.
type Exemption struct {
	Package   string   `json:"package"`
	Kind      string   `json:"kind"`
	ID        string   `json:"id"`
	Status    string   `json:"status"`
	Reason    string   `json:"reason"`
	Category  string   `json:"category"`
	Rationale string   `json:"rationale"`
	Evidence  []string `json:"evidence"`
}

type ExemptionDecision struct {
	ObservedStatus string   `json:"observedStatus"`
	Category       string   `json:"category"`
	Rationale      string   `json:"rationale"`
	Evidence       []string `json:"evidence"`
}

// ExemptionRegistry can only be populated by strict parsing and evidence validation.
type ExemptionRegistry struct {
	entries []Exemption
	digest  string
}

func ParseExemptions(data []byte, evidence fs.FS) (ExemptionRegistry, error) {
	if err := singleYAMLDocument(data); err != nil {
		return ExemptionRegistry{}, err
	}
	var doc struct {
		SchemaVersion int         `json:"schemaVersion"`
		Entries       []Exemption `json:"entries"`
	}
	if err := yaml.UnmarshalStrict(data, &doc); err != nil {
		return ExemptionRegistry{}, fmt.Errorf("invalid exemptions: %w", err)
	}
	if doc.SchemaVersion != 1 || doc.Entries == nil {
		return ExemptionRegistry{}, fmt.Errorf("exemptions require schemaVersion 1 and an explicit entries list")
	}
	seen := map[string]bool{}
	for _, e := range doc.Entries {
		key := exemptionKey(e.Package, e.Kind, e.ID)
		if seen[key] {
			return ExemptionRegistry{}, fmt.Errorf("duplicate exemption %s", key)
		}
		seen[key] = true
		if err := e.validate(evidence); err != nil {
			return ExemptionRegistry{}, fmt.Errorf("exemption %s: %w", key, err)
		}
	}
	return ExemptionRegistry{entries: doc.Entries, digest: fmt.Sprintf("%x", sha256.Sum256(data))}, nil
}

// UnmarshalStrict alone ignores subsequent YAML documents. Reject the stream
// before interpreting it so no authored registration can silently disappear.
func singleYAMLDocument(data []byte) error {
	decoder := yamlstream.NewDecoder(bytes.NewReader(data))
	var document any
	if err := decoder.Decode(&document); err != nil {
		return fmt.Errorf("invalid exemptions: %w", err)
	}
	if err := decoder.Decode(&document); err != io.EOF {
		return fmt.Errorf("exemptions must contain exactly one YAML document")
	}
	return nil
}

func (e Exemption) validate(evidence fs.FS) error {
	if strings.TrimSpace(e.Package) == "" || strings.TrimSpace(e.ID) == "" {
		return fmt.Errorf("package and check ID are required")
	}
	if e.Status != "gap" && e.Status != "blocked" {
		return fmt.Errorf("status must be an observed gap or blocked result")
	}
	if !e.supported() {
		return fmt.Errorf("unsupported kind/reason/category combination")
	}
	if !strings.ContainsFunc(e.Rationale, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
		return fmt.Errorf("a Chinese rationale is required")
	}
	if len(e.Evidence) == 0 {
		return fmt.Errorf("evidence is required")
	}
	for _, ref := range e.Evidence {
		if err := validateEvidence(evidence, ref); err != nil {
			return err
		}
	}
	return nil
}

func (e Exemption) supported() bool {
	switch e.Category {
	case "irreversible":
		return e.Kind == "mutation" && e.Reason == "rollback_unavailable"
	case "no_readonly_probe":
		return e.Kind == "probe" && e.Reason == "probe_unavailable"
	case "initial_state":
		switch e.Reason {
		case "empty_data":
			return e.Kind == "dataset" || e.Kind == "readonly"
		case "not_found":
			return e.Kind == "probe" || e.Kind == "dataset" || e.Kind == "readonly"
		case "write_not_exercised", "rollback_not_exercised":
			return e.Kind == "mutation"
		}
	}
	return false
}

func validateEvidence(evidence fs.FS, ref string) error {
	path, symbol, hasSymbol := strings.Cut(ref, "#")
	if !fs.ValidPath(path) || evidence == nil {
		return fmt.Errorf("invalid evidence path %q", ref)
	}
	data, err := fs.ReadFile(evidence, path)
	if err != nil {
		return fmt.Errorf("evidence %q: %w", ref, err)
	}
	if !hasSymbol && strings.HasSuffix(path, ".md") && len(strings.TrimSpace(string(data))) > 0 {
		return nil
	}
	if !strings.HasSuffix(path, "_test.go") || !strings.HasPrefix(symbol, "Test") {
		return fmt.Errorf("evidence %q must reference a report or a Go test symbol", ref)
	}
	file, err := parser.ParseFile(token.NewFileSet(), path, data, 0)
	if err != nil {
		return fmt.Errorf("evidence %q: %w", ref, err)
	}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == symbol {
			return nil
		}
	}
	return fmt.Errorf("evidence test %q no longer exists", ref)
}

func exemptionKey(pkg, kind, id string) string { return pkg + "/" + kind + "/" + id }

// WithExemptions preserves every observation and returns an independently classified
// report. Validate the complete registration before publishing any changed status.
func (r Report) WithExemptions(registry ExemptionRegistry) (Report, error) {
	if registry.digest == "" {
		return Report{}, fmt.Errorf("exemptions have not been validated")
	}
	observations := map[string]Check{}
	for _, p := range r.Packages {
		for _, c := range p.Checks {
			observations[exemptionKey(p.ID, c.Kind, c.ID)] = c
		}
	}
	decisions := map[string]*ExemptionDecision{}
	for _, e := range registry.entries {
		key := exemptionKey(e.Package, e.Kind, e.ID)
		c, found := observations[key]
		if !found || c.Status != e.Status || c.Reason != e.Reason {
			return Report{}, fmt.Errorf("stale exemption %s: expected %s/%s, observed %s/%s (present=%t)", key, e.Status, e.Reason, c.Status, c.Reason, found)
		}
		if e.Category == "irreversible" && !c.DeclaredIrreversible {
			return Report{}, fmt.Errorf("exemption %s requires an explicit irreversible binding", key)
		}
		decisions[key] = &ExemptionDecision{ObservedStatus: c.Status, Category: e.Category, Rationale: e.Rationale, Evidence: slices.Clone(e.Evidence)}
	}
	r.Packages = slices.Clone(r.Packages)
	for i := range r.Packages {
		r.Packages[i] = exemptPackage(r.Packages[i], decisions)
	}
	r.ExemptionsDigest = registry.digest
	return r, nil
}

func exemptPackage(p PackageResult, decisions map[string]*ExemptionDecision) PackageResult {
	p.Checks = slices.Clone(p.Checks)
	for i, c := range p.Checks {
		if decision := decisions[exemptionKey(p.ID, c.Kind, c.ID)]; decision != nil {
			p.Checks[i].Status, p.Checks[i].Exemption = "not_applicable", decision
		}
	}
	return p
}

// RunRegistered is the publishing path. Run and AuditPackage remain raw so batch
// lifecycle tests cannot accidentally accept a registration instead of execution.
func RunRegistered(ctx context.Context, root string) (Report, error) {
	evidence := os.DirFS(root)
	data, err := fs.ReadFile(evidence, ExemptionsPath)
	if err != nil {
		return Report{}, err
	}
	registry, err := ParseExemptions(data, evidence)
	if err != nil {
		return Report{}, err
	}
	r, err := Run(ctx)
	if err != nil {
		return Report{}, err
	}
	return r.WithExemptions(registry)
}
