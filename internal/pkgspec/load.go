package pkgspec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	specs "github.com/JimWen/secfabric/docs/spec/schemas"
	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/schema"
	js "github.com/santhosh-tekuri/jsonschema/v6"
	yamlv3 "gopkg.in/yaml.v3"
	"sigs.k8s.io/yaml"
)

var staticSchemas sync.Map

func loadStaticSchema(kind string) (*js.Schema, error) {
	if cached, ok := staticSchemas.Load(kind); ok {
		return cached.(*js.Schema), nil
	}
	raw, err := specs.Files.ReadFile(kind + ".schema.json")
	if err != nil {
		return nil, err
	}
	var spec any
	if err = json.Unmarshal(raw, &spec); err != nil {
		return nil, err
	}
	compiled, err := schema.Compile(spec)
	if err != nil {
		return nil, err
	}
	actual, _ := staticSchemas.LoadOrStore(kind, compiled)
	return actual.(*js.Schema), nil
}

func Load(source string) (*Package, Report) {
	r := Report{Errors: []Issue{}, Warnings: []Issue{}}
	reader := fileReader{files: map[string][]byte{}, seen: map[string]bool{}, report: &r}
	info, err := os.Lstat(source)
	if err == nil {
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			err = fmt.Errorf("package root must not be a symlink")
		case info.IsDir():
			err = reader.directory(source)
		case info.Mode().IsRegular():
			err = reader.archive(source)
		default:
			err = fmt.Errorf("package must be a directory or archive")
		}
	}
	if err != nil {
		r.Errors = append(r.Errors, Issue{source, "$", "archive", err.Error()})
		return nil, r
	}
	return decodeFiles(reader.files, r)
}

// FromFiles restores canonical package files without extracting an archive.
// It applies the same path, size, count and validation boundaries as Load.
func FromFiles(files map[string][]byte) (*Package, Report) {
	checked, r := checkedFiles(files)
	if len(r.Errors) > 0 {
		return nil, r
	}
	return decodeFiles(checked, r)
}

func checkedFiles(files map[string][]byte) (map[string][]byte, Report) {
	r := Report{Errors: []Issue{}, Warnings: []Issue{}}
	reader := fileReader{files: map[string][]byte{}, seen: map[string]bool{}, report: &r}
	for _, name := range sortedFiles(files) {
		if err := reader.add(name, int64(len(files[name])), bytes.NewReader(files[name])); err != nil {
			r.Errors = append(r.Errors, Issue{name, "$", "archive", err.Error()})
			return nil, r
		}
	}
	return reader.files, r
}
func decodeFiles(files map[string][]byte, r Report) (*Package, Report) {
	flat, err := flattenSource(files)
	if err != nil {
		r.Errors = append(r.Errors, Issue{"upstream", "$", "layer", err.Error()})
		return nil, r
	}
	return decodePackage(flat, r, false)
}

func decodePackage(files map[string][]byte, r Report, legacyStateTime bool) (*Package, Report) {
	p := &Package{Files: files, Digest: digest(files), legacyStateTime: legacyStateTime}
	for _, required := range []string{"package.yaml", "connector.yaml", "tests/probe.yaml", "README.md"} {
		if _, ok := p.Files[required]; !ok {
			r.Errors = append(r.Errors, Issue{required, "$", "required", "required file is missing"})
		}
	}
	for _, name := range sortedFiles(p.Files) {
		if err := p.decode(name, &r); err != nil {
			r.Errors = append(r.Errors, Issue{name, "$", "decode", err.Error()})
		}
	}
	if len(p.Operations) == 0 {
		r.Errors = append(r.Errors, Issue{"operations/*.yaml", "operations", "required", "at least one operation is required"})
	}
	if len(r.Errors) == 0 {
		validate(p, &r)
	}
	if len(r.Errors) == 0 {
		p.applyLiveEvidence()
		p.applyLabEvidence()
	}
	return p, r
}
func fileKind(name string) string {
	switch name {
	case "package.yaml":
		return "package"
	case "connector.yaml":
		return "connector"
	case "interfaces.yaml":
		return "interfaces"
	case "datasets.yaml":
		return "datasets"
	case "capabilities.yaml":
		return "capabilities"
	case "tests/probe.yaml":
		return "probe"
	}
	if strings.HasPrefix(name, "operations/") {
		return "operations"
	}
	if strings.HasPrefix(name, "tests/cases/") {
		return "cases"
	}
	return ""
}
func (p *Package) decode(name string, r *Report) error {
	kind := fileKind(name)
	if kind == "" {
		return nil
	}
	b, err := yaml.YAMLToJSONStrict(p.Files[name])
	if err != nil {
		return err
	}
	var doc any
	if err = json.Unmarshal(b, &doc); err != nil {
		return err
	}
	compiled, err := loadStaticSchema(kind)
	if err != nil {
		return err
	}
	if err = compiled.Validate(doc); err != nil {
		appendSchemaIssues(name, err, r)
		return nil
	}
	return p.decodeTyped(kind, name, b)
}
func (p *Package) decodeTyped(kind, name string, b []byte) error {
	switch kind {
	case "package":
		return json.Unmarshal(b, p)
	case "connector":
		if err := json.Unmarshal(b, &p.Connector); err != nil {
			return err
		}
		if err := p.restoreCredentialOrder(); err != nil {
			return err
		}
		return p.restoreVarOrder()
	case "probe":
		var v struct {
			Probe Probe `json:"probe"`
		}
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		p.Probe = v.Probe
	case "operations":
		var v struct {
			Operations []Operation `json:"operations"`
		}
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		for i := range v.Operations {
			v.Operations[i].File = name
		}
		p.Operations = append(p.Operations, v.Operations...)
	case "capabilities":
		var v struct {
			Definitions []capability.Definition `json:"definitions"`
			Bindings    []Binding               `json:"bindings"`
		}
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		p.Bindings = v.Bindings
		p.Definitions = v.Definitions
	case "interfaces":
		var v struct {
			Interfaces []InterfaceClassification `json:"interfaces"`
		}
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		p.Interfaces = v.Interfaces
	case "datasets":
		var v struct {
			Datasets   []Dataset       `json:"datasets"`
			Extensions []datakind.Kind `json:"extensions"`
		}
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		p.Datasets = v.Datasets
		p.DataExtensions = v.Extensions
	case "cases":
		var v struct {
			Cases []TestCase `json:"cases"`
		}
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		for i := range v.Cases {
			v.Cases[i].File = name
		}
		p.Cases = append(p.Cases, v.Cases...)
	}
	return nil
}
func appendSchemaIssues(file string, err error, r *Report) {
	e, ok := err.(*js.ValidationError)
	if !ok {
		r.Errors = append(r.Errors, Issue{file, "$", "schema", err.Error()})
		return
	}
	if len(e.Causes) > 0 {
		for _, cause := range e.Causes {
			appendSchemaIssues(file, cause, r)
		}
		return
	}
	r.Errors = append(r.Errors, Issue{file, "$/" + strings.Join(e.InstanceLocation, "/"), "schema", e.Error()})
}
func (p *Package) restoreVarOrder() error {
	var target *SignAuth
	path := []string{"auth", "sign", "vars"}
	switch p.Connector.Auth.Type {
	case "sign":
		target = &p.Connector.Auth.Sign
	case "session":
		target = p.Connector.Auth.Session.Apply.Sign
		path = []string{"auth", "session", "apply", "sign", "vars"}
	}
	if target == nil {
		return nil
	}
	return p.restoreSignOrder(target, path)
}

func (p *Package) restoreSignOrder(target *SignAuth, path []string) error {
	var root yamlv3.Node
	if err := yamlv3.Unmarshal(p.Files["connector.yaml"], &root); err != nil {
		return err
	}
	node := root.Content[0]
	for _, key := range path {
		node = mappingChild(node, key)
		if node == nil && len(target.Vars) > 0 {
			return fmt.Errorf("%s: use explicit mappings; YAML merge keys are not supported", strings.Join(path, "."))
		}
		if node == nil {
			return nil
		}
	}
	for node.Kind == yamlv3.AliasNode {
		node = node.Alias
	}
	target.Vars = nil
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == "<<" {
			return fmt.Errorf("%s: YAML merge keys are not supported; declaration order must be explicit", strings.Join(path, "."))
		}
		var source string
		if err := node.Content[i+1].Decode(&source); err != nil {
			return err
		}
		target.Vars = append(target.Vars, NamedExpr{Name: node.Content[i].Value, Expr: source})
	}
	return nil
}
func mappingChild(node *yamlv3.Node, key string) *yamlv3.Node {
	for node.Kind == yamlv3.AliasNode {
		node = node.Alias
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}
