package main

import (
	"fmt"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/pkgspec"
	packagedata "github.com/JimWen/secfabric/packages"
	"time"
)

type readCase struct {
	Kind, ID string
	Recipe   mockaudit.ReadInput
}
type member struct {
	Entry      catalog.Entry
	Package    *pkgspec.Package
	Definition mock.Definition
	Reads      []readCase
	DeviceID   int64
}

func eligible(e catalog.Entry) bool {
	if !e.Installable {
		return false
	}
	if len(e.Datasets) > 0 {
		return true
	}
	for _, c := range e.Support.Capabilities {
		if c.Kind == "readonly" {
			return true
		}
	}
	return false
}
func readonlyCount(p *pkgspec.Package) int {
	n := 0
	for _, b := range p.Bindings {
		c, _ := p.Capability(b.Capability)
		if c.Kind == "readonly" {
			n++
		}
	}
	return n
}
func inventory(now time.Time) ([]member, error) {
	entries, err := catalog.Entries()
	if err != nil {
		return nil, err
	}
	definitions := map[string]mock.Definition{}
	for _, d := range mock.List() {
		definitions[d.ID] = d
	}
	fleet := []member{}
	for _, entry := range entries {
		if !eligible(entry) {
			continue
		}
		files, err := packagedata.Files(entry.Path)
		if err != nil {
			return nil, err
		}
		p, validation := pkgspec.FromFiles(files)
		if len(validation.Errors) > 0 {
			return nil, fmt.Errorf("invalid package %s", entry.ID)
		}
		d, ok := definitions[entry.Mock]
		if !ok {
			return nil, fmt.Errorf("missing mock for %s", entry.ID)
		}
		f := member{Entry: entry, Package: p, Definition: d}
		for _, dataset := range p.Datasets {
			f.Reads = append(f.Reads, readCase{Kind: "dataset", ID: dataset.ID})
		}
		for _, b := range p.Bindings {
			c, _ := p.Capability(b.Capability)
			if c.Kind == "readonly" {
				f.Reads = append(f.Reads, readCase{Kind: "readonly", ID: b.Capability})
			}
		}
		for i := range f.Reads {
			r := &f.Reads[i]
			r.Recipe, err = mockaudit.ReadRecipe(p, r.Kind, r.ID, now)
			if err != nil {
				return nil, err
			}
			if entry.Category == "cmdb" && r.ID == "asset.lookup" {
				r.Recipe.Input = map[string]any{"ip": "192.0.2.10"}
			}
		}
		fleet = append(fleet, f)
	}
	return fleet, nil
}
