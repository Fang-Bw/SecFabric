package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"sigs.k8s.io/yaml"
)

type OperationCoverage struct {
	Operation     string `json:"operation"`
	Cases         int    `json:"cases"`
	SemanticEqual bool   `json:"semanticEqual"`
	RequestEqual  bool   `json:"requestEqual"`
}

func loadProfile(directory string) ([]Rule, error) {
	rules := defaultRules()
	data, err := os.ReadFile(filepath.Join(directory, "tests", "parity", "profile.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return rules, nil
	}
	if err != nil {
		return nil, err
	}
	data, err = yaml.YAMLToJSONStrict(data)
	if err != nil {
		return nil, err
	}
	var profile struct {
		Rules []Rule `json:"rules"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&profile); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("profile must contain one document")
	}
	rules = append(rules, profile.Rules...)
	return rules, validateRules(rules)
}
func rulesForOperation(rules []Rule, operation string) []Rule {
	out := []Rule{}
	for _, r := range rules {
		if len(r.Operations) == 0 || slices.Contains(r.Operations, operation) {
			out = append(out, r)
		}
	}
	return out
}
func mappedCoverage(p *pkgspec.Package, cases []CaseResult) ([]OperationCoverage, bool) {
	names := map[string]bool{}
	add := func(operation string) {
		if operation != "" {
			names[operation] = true
		}
	}
	for _, d := range p.Datasets {
		add(d.Operation)
	}
	for _, b := range p.Bindings {
		for _, s := range b.Steps {
			add(s.Operation)
		}
		for _, s := range b.Rollback {
			add(s.Operation)
		}
		if b.Snapshot != nil {
			add(b.Snapshot.Operation)
		}
		if b.Verify != nil {
			add(b.Verify.Operation)
		}
	}
	keys := make([]string, 0, len(names))
	for key := range names {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	out := make([]OperationCoverage, 0, len(keys))
	complete := len(keys) > 0
	for _, op := range keys {
		entry := OperationCoverage{Operation: op, SemanticEqual: true}
		for _, c := range cases {
			if c.Operation == op {
				entry.Cases++
				entry.SemanticEqual = entry.SemanticEqual && c.Status == "passed" && c.SemanticEqual
			}
		}
		entry.SemanticEqual = entry.SemanticEqual && entry.Cases > 0
		complete = complete && entry.SemanticEqual
		out = append(out, entry)
	}
	return out, complete
}
