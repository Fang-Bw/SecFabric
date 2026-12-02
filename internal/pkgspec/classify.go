package pkgspec

import (
	"sort"
	"strings"
)

// ClassificationReport separates coverage from review completion. Coverage is a
// percentage of readonly operations, including conservative raw suggestions.
type ClassificationReport struct {
	TotalReadonly     int            `json:"totalReadonly"`
	Classified        int            `json:"classified"`
	Confirmed         int            `json:"confirmed"`
	Suggested         int            `json:"suggested"`
	Coverage          float64        `json:"coverage"`
	ConfirmedCoverage float64        `json:"confirmedCoverage"`
	Classes           map[string]int `json:"classes"`
	Unclassified      []string       `json:"unclassified"`
	Hidden            []string       `json:"hidden"`
}

func Classify(p *Package) ClassificationReport {
	report := ClassificationReport{Classes: map[string]int{}, Unclassified: []string{}, Hidden: []string{}}
	for _, class := range []string{"dataset", "capability", "device-status", "config", "metric", "audit", "raw", "hidden"} {
		report.Classes[class] = 0
	}
	entries := map[string]InterfaceClassification{}
	for _, entry := range p.Interfaces {
		entries[entry.Operation] = entry
	}
	for _, op := range p.Operations {
		if op.Kind != "readonly" {
			continue
		}
		report.TotalReadonly++
		entry, ok := entries[op.ID]
		if !ok {
			report.Unclassified = append(report.Unclassified, op.ID)
			continue
		}
		report.Classified++
		report.Classes[entry.Class]++
		if entry.Status == "confirmed" {
			report.Confirmed++
		} else {
			report.Suggested++
		}
		if entry.Class == "hidden" {
			report.Hidden = append(report.Hidden, op.ID)
		}
	}
	sort.Strings(report.Unclassified)
	sort.Strings(report.Hidden)
	if report.TotalReadonly > 0 {
		report.Coverage = float64(report.Classified) * 100 / float64(report.TotalReadonly)
		report.ConfirmedCoverage = float64(report.Confirmed) * 100 / float64(report.TotalReadonly)
	}
	return report
}

// SuggestInterfaces derives conservative suggestions from existing mappings and
// operation names/titles/tags. It never changes the package or confirms review.
// Without an implemented target, the operation stays raw and its note records
// the possible future mapping; this cannot invent a nonexistent dataset.
func SuggestInterfaces(p *Package) []InterfaceClassification {
	result := []InterfaceClassification{}
	for _, op := range p.Operations {
		if op.Kind != "readonly" {
			continue
		}
		result = append(result, suggestInterface(p, op))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Operation < result[j].Operation })
	return result
}
func suggestInterface(p *Package, op Operation) InterfaceClassification {
	entry := InterfaceClassification{Operation: op.ID, Class: "raw", Status: "suggested", FieldSource: interfaceSource(op)}
	text := strings.ToLower(op.ID + " " + op.Title["en"] + " " + op.Title["zh"] + " " + strings.Join(op.Tags, " "))
	if sensitiveInterface(text) {
		entry.Class = "hidden"
		entry.Note = "Sensitive credential/authentication interface; review required."
		return entry
	}
	for _, dataset := range p.Datasets {
		if dataset.Operation == op.ID && dataset.FieldSource != "" && dataset.FieldSource != "none" {
			entry.FieldSource = dataset.FieldSource
			entry.Class, entry.Target = datasetClass(dataset), dataset.ID
			return entry
		}
	}
	for _, binding := range p.Bindings {
		definition, ok := p.Capability(binding.Capability)
		if !ok || definition.Kind != "readonly" || !containsOperation(binding, op.ID) || binding.FieldSource == "" || binding.FieldSource == "none" {
			continue
		}
		entry.FieldSource = binding.FieldSource
		entry.Class, entry.Target = "capability", binding.Capability
		if entry.Target == "device.status.read" {
			entry.Class = "device-status"
		}
		return entry
	}
	entry.Note = "Review required; " + suggestedDestination(text) + ". Remains raw until a verified target mapping exists."
	return entry
}
func containsOperation(binding Binding, id string) bool {
	for _, operation := range bindingOperations(binding) {
		if operation == id {
			return true
		}
	}
	return false
}
func interfaceSource(op Operation) string {
	switch {
	case strings.Contains(op.SourceRef, "octobus@"):
		return "octobus-impl"
	case strings.Contains(strings.ToLower(op.SourceRef), "flocks"):
		return "flocks"
	default:
		return "none"
	}
}
func sensitiveInterface(text string) bool {
	for _, term := range []string{"apikey.secret", "get.recovery.code", "get.captcha", "get.pubkey", "get.notice.send.key", "getapitoken", "getcurrentuserotpconfig", "getpublickey"} {
		if strings.Contains(text, term) {
			return true
		}
	}
	return false
}
func suggestedDestination(text string) string {
	groups := []struct {
		class string
		words []string
	}{
		{"device-status", []string{"system.info", "status", "cpu", "memory", "license", "运行状态"}},
		{"capability", []string{"blocklist", "allowlist", "whitelist", "policy", "addressgroup", "白名单", "黑名单"}},
		{"audit", []string{"audit", "admin.log", "审计"}},
		{"metric", []string{"stat", "trend", "top.", "统计", "趋势"}},
		{"config", []string{"config", "route", "dns", "ntp", "配置", "路由"}},
		{"dataset", []string{"event", "alert", "log", "asset", "vuln", "host", "告警", "资产"}},
	}
	for _, group := range groups {
		for _, word := range group.words {
			if strings.Contains(text, word) {
				return "candidate class: " + group.class
			}
		}
	}
	return "candidate class: raw"
}
