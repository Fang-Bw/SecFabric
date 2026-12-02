// Package scaffold writes independently authored, unverified package templates.
package scaffold

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
)

type Options struct{ Category, Vendor, Product, Version, Octobus string }

var identifier = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)
var version = regexp.MustCompile(`^[a-zA-Z0-9]+(?:[._-][a-zA-Z0-9]+)*$`)

func Create(root string, o Options) (string, error) {
	if !identifier.MatchString(o.Category) || !identifier.MatchString(o.Vendor) || !identifier.MatchString(o.Product) || (o.Version != "" && !version.MatchString(o.Version)) || (o.Octobus != "" && !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`).MatchString(o.Octobus)) {
		return "", fmt.Errorf("use safe category/vendor/product identifiers and version/service names")
	}
	name := o.Vendor + "-" + o.Product
	if o.Version != "" {
		name += "-v" + strings.ToLower(strings.NewReplacer(".", "-", "_", "-").Replace(strings.TrimPrefix(o.Version, "v")))
	}
	path := filepath.Join("packages", o.Category, name)
	files, err := templates(o, name, path)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err = checkDestination(root, name); err != nil {
			return "", err
		}
	}
	created := []string{}
	for _, name := range names {
		path := filepath.Join(root, name)
		if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			break
		}
		var f *os.File
		f, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			break
		}
		created = append(created, path)
		_, writeErr := f.Write(files[name])
		closeErr := f.Close()
		if writeErr != nil {
			err = writeErr
			break
		}
		if closeErr != nil {
			err = closeErr
			break
		}
	}
	if err != nil {
		for _, name := range created {
			_ = os.Remove(name)
		}
		return "", err
	}
	return filepath.ToSlash(path), nil
}

func checkDestination(root, name string) error {
	path := filepath.Join(root, name)
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("refusing to overwrite %s", name)
	} else if !os.IsNotExist(err) {
		return err
	}
	for parent := filepath.Dir(path); ; parent = filepath.Dir(parent) {
		info, err := os.Lstat(parent)
		if err == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
			return fmt.Errorf("unsafe scaffold parent %s", parent)
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if parent == "." || parent == filepath.Dir(parent) {
			return nil
		}
	}
}

func templates(o Options, name, path string) (map[string][]byte, error) {
	files := map[string][]byte{}
	add := func(file string, value any) error {
		var data bytes.Buffer
		encoder := json.NewEncoder(&data)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		err := encoder.Encode(value)
		if err == nil {
			files[filepath.Join(path, file)] = data.Bytes()
		}
		return err
	}
	ref, source := "", "manual"
	if o.Octobus != "" {
		ref = "octobus@<commit>:services/" + o.Octobus + "#"
		source = "octobus"
	}
	values := packageTemplates(o, name, ref, source)

	for file, value := range values {
		if err := add(file, value); err != nil {
			return nil, err
		}
	}
	files[filepath.Join(path, "README.md")] = []byte("# " + name + "\n\nUnverified authoring scaffold. Empty templates intentionally provide no device capabilities.\n\n## Facts and coverage\n\nRecord independently verified API facts, field provenance, permissions and version differences. Source prefix: `" + ref + "`. No reference content is read or copied by scaffold. Replace all placeholders before running parity.\n\n## Authoring checklist\n\n- Fill operations and classify every interface; keep mutations governed.\n- Add dataset mappings and fixed-clock offline cases. State kinds use `event_time: now`; vendor dates belong to `first_seen`, `last_seen`, or `updated_time`.\n- Add dataset `requiresConfig` and bounded `limits.timeout` when needed.\n- Implement the mock in this package's own vendor directory and registration file.\n- Run pkg validate, pkg test and parity; document remaining output differences. Do not claim verification from empty templates.\n- Follow docs/rounds/parallel-contract.md; edit only this batch's files.\n")
	mockPath := filepath.Join("internal/mock/vendors", o.Category, o.Vendor, strings.TrimPrefix(name, o.Vendor+"-"))
	stub := `package mockvendor
import "net/http"
// New is a placeholder. Replace with an independently authored fixture server.
func New(seed int64, credential string) http.Handler { return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w,"mock not implemented",http.StatusNotImplemented) }) }
`
	registry := fmt.Sprintf("package mock\nimport (\"net/http\"\nvendor %q\n)\nfunc init() { Register(Definition{ID:%q},func(o Options) http.Handler { return vendor.New(o.Seed,o.Credential) }) }\n", "github.com/JimWen/secfabric/"+filepath.ToSlash(mockPath), o.Category+"/"+name)
	for file, code := range map[string]string{filepath.Join(mockPath, "server.go"): stub, filepath.Join("internal/mock", "registry_"+strings.ReplaceAll(o.Category+"_"+name, "-", "_")+".go"): registry} {
		formatted, err := format.Source([]byte(code))
		if err != nil {
			return nil, err
		}
		files[file] = formatted
	}
	return files, nil
}

func packageTemplates(o Options, name, ref, source string) map[string]any {
	identity := func(id string) pkgspec.CatalogIdentity {
		return pkgspec.CatalogIdentity{ID: id, Title: pkgspec.Localized{"en": id, "zh": id}}
	}
	manifest := pkgspec.Package{
		APIVersion: "secfabric.io/v1", Kind: "Package",
		Metadata: pkgspec.Metadata{
			Name: name, Version: "0.1.0", Vendor: o.Vendor, Product: o.Product, ProductVersions: o.Version,
			DisplayName: pkgspec.Localized{"en": name, "zh": name}, License: "Apache-2.0", Redistributable: true,
			DeviceTypes: []string{o.Category}, Source: pkgspec.Source{Kind: "native", From: source, Ref: ref},
		},
		Spec: pkgspec.PackageSpec{Engine: ">=1.0.0"},
		Catalog: &pkgspec.CatalogMetadata{
			Category: o.Category, Vendor: identity(o.Vendor), Product: identity(o.Product), Tier: "optional",
			Sources: []string{source}, Verification: "none", Mock: o.Category + "/" + name, Tags: []string{"draft"},
		},
	}
	connector := map[string]any{
		"transport": "http",
		"http":      map[string]any{"baseURL": "${config.base_url}", "tlsVerify": true, "timeout": "10s"},
		"auth":      map[string]any{"type": "none"},
		"credentials": map[string]any{
			"type": "object", "required": []string{"base_url"},
			"properties": map[string]any{"base_url": map[string]any{"type": "string", "format": "uri"}},
		},
	}
	emptyCall := func() map[string]any {
		return map[string]any{"input": map[string]any{}, "config": map[string]any{}, "secret": map[string]any{}}
	}
	reference, sfp := emptyCall(), emptyCall()
	reference["service"], reference["method"] = o.Octobus, "<Service>/<Method>"
	sfp["operation"] = "<operation>"
	return map[string]any{
		"package.yaml": manifest, "connector.yaml": connector,
		"interfaces.yaml":           map[string]any{"interfaces": []any{}},
		"datasets.yaml":             map[string]any{"datasets": []any{}},
		"capabilities.yaml":         map[string]any{"bindings": []any{}},
		"operations/main.yaml":      map[string]any{"operations": []any{}},
		"tests/cases/template.yaml": map[string]any{"cases": []any{}},
		"tests/parity/template.json": map[string]any{
			"name": "replace-with-observed-operation", "sourceRef": ref + "<Method>",
			"reference": reference, "sfp": sfp, "upstream": []any{}, "masks": []any{},
		},
	}
}
