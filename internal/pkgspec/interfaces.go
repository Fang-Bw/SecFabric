package pkgspec

import (
	"fmt"
	"slices"
)

// InterfaceClassification records an explicit, reviewable readonly API decision.
// Suggested entries count as classified, but never as human-confirmed coverage.
type InterfaceClassification struct {
	Operation   string `json:"operation"`
	Class       string `json:"class"`
	Target      string `json:"target,omitempty"`
	FieldSource string `json:"fieldSource"`
	Status      string `json:"status"`
	Note        string `json:"note,omitempty"`
}

// IsHidden applies independently of review status: a suggested sensitive API is
// already denied until its classification is explicitly changed.
func (p *Package) IsHidden(id string) bool {
	for _, entry := range p.Interfaces {
		if entry.Operation == id && entry.Class == "hidden" {
			return true
		}
	}
	return false
}

// VisibleOperations is the public projection used by raw-operation selectors.
func (p *Package) VisibleOperations() []Operation {
	result := []Operation{}
	for _, op := range p.Operations {
		if !p.IsHidden(op.ID) {
			result = append(result, op)
		}
	}
	return result
}

func (v *validator) interfaces() {
	seen := map[string]bool{}
	for i, entry := range v.p.Interfaces {
		path := fmt.Sprintf("interfaces[%d]", i)
		if seen[entry.Operation] {
			v.issue("interfaces.yaml", path, "duplicate", "duplicate operation classification: "+entry.Operation)
		}
		seen[entry.Operation] = true
		if entry.FieldSource == "none" && entry.Class != "raw" && entry.Class != "hidden" {
			v.issue("interfaces.yaml", path+".fieldSource", "field-source", "mapped interfaces require a field source; none is only valid for raw or hidden operations")
		}
		v.reference("interfaces.yaml", path+".operation", entry.Operation)
		if !v.interfaceTarget(entry) {
			v.issue("interfaces.yaml", path+".target", "target", "classification target must exist and match the class and operation")
		}
	}
	v.hiddenReferences()
}

func (v *validator) interfaceTarget(entry InterfaceClassification) bool {
	switch entry.Class {
	case "raw", "hidden":
		return entry.Target == ""
	case "capability", "device-status":
		return v.capabilityTarget(entry)
	case "dataset", "config", "metric", "audit":
		return v.datasetTarget(entry)
	}
	return false
}

func (v *validator) capabilityTarget(entry InterfaceClassification) bool {
	if entry.Class == "device-status" && entry.Target != "device.status.read" {
		return false
	}
	definition, ok := v.p.Capability(entry.Target)
	if !ok || definition.Kind != "readonly" {
		return false
	}
	for _, binding := range v.p.Bindings {
		if binding.Capability == entry.Target && slices.Contains(bindingOperations(binding), entry.Operation) {
			return true
		}
	}
	return false
}

func (v *validator) datasetTarget(entry InterfaceClassification) bool {
	for _, dataset := range v.p.Datasets {
		if dataset.Operation == entry.Operation && datasetClass(dataset) == entry.Class && datasetTargetMatches(dataset, entry.Target) {
			return true
		}
	}
	return false
}
func datasetClass(dataset Dataset) string {
	if dataset.Kind == "config" || dataset.Kind == "metric" {
		return dataset.Kind
	}
	if dataset.Kind == "event" && slices.Contains(dataset.DataTypes, "audit") {
		return "audit"
	}
	return "dataset"
}
func datasetTargetMatches(dataset Dataset, target string) bool {
	if target == dataset.ID || target == dataset.Kind {
		return true
	}
	for _, subtype := range dataset.DataTypes {
		if target == dataset.Kind+"/"+subtype {
			return true
		}
	}
	return false
}
func bindingOperations(binding Binding) []string {
	ids := []string{}
	for _, step := range append(slices.Clone(binding.Steps), binding.Rollback...) {
		ids = append(ids, step.Operation)
	}
	if binding.Snapshot != nil {
		ids = append(ids, binding.Snapshot.Operation)
	}
	if binding.Verify != nil {
		ids = append(ids, binding.Verify.Operation)
	}
	return ids
}
func (v *validator) hiddenReferences() {
	for _, binding := range v.p.Bindings {
		for _, id := range bindingOperations(binding) {
			if v.p.IsHidden(id) {
				v.issue("capabilities.yaml", "bindings."+binding.Capability, "SF_OPERATION_HIDDEN", "hidden operation cannot be referenced: "+id)
			}
		}
	}
	for _, dataset := range v.p.Datasets {
		if v.p.IsHidden(dataset.Operation) {
			v.issue("datasets.yaml", "datasets."+dataset.ID, "SF_OPERATION_HIDDEN", "hidden operation cannot be referenced: "+dataset.Operation)
		}
	}
}

// RequireCompleteClassification applies only to packages shipped in the catalog.
// External SFP v1 packages keep unclassified readonly operations available as raw.
func RequireCompleteClassification(p *Package) error {
	unclassified := Classify(p).Unclassified
	if len(unclassified) > 0 {
		return fmt.Errorf("unclassified readonly operations: %v", unclassified)
	}
	return nil
}
