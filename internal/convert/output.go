package convert

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
)

// Finalize regenerates canonical files, validates them and executes all offline cases.
// Files such as LICENSE, NOTICE, README and live tests survive regeneration.
func Finalize(ctx context.Context, p *pkgspec.Package, r *Report) (*pkgspec.Package, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if p == nil || r == nil {
		return nil, fmt.Errorf("package and conversion report are required")
	}
	prepareInterfaces(p)
	files := map[string][]byte{}
	for name, data := range p.Files {
		if !generatedFile(name) {
			files[name] = data
		}
	}
	docs := map[string]any{"interfaces.yaml": map[string]any{"interfaces": p.Interfaces}, "package.yaml": p, "connector.yaml": p.Connector, "tests/probe.yaml": map[string]any{"probe": p.Probe}}
	for start := 0; start < len(p.Operations); start += 100 {
		end := min(start+100, len(p.Operations))
		docs[fmt.Sprintf("operations/%03d.yaml", start/100+1)] = map[string]any{"operations": p.Operations[start:end]}
	}
	for start := 0; start < len(p.Cases); start += 100 {
		end := min(start+100, len(p.Cases))
		docs[fmt.Sprintf("tests/cases/%03d.yaml", start/100+1)] = map[string]any{"cases": p.Cases[start:end]}
	}
	delete(files, "capabilities.yaml")
	if len(p.Bindings) > 0 || len(p.Definitions) > 0 {
		docs["capabilities.yaml"] = map[string]any{"bindings": p.Bindings, "definitions": p.Definitions}
	}
	for name, doc := range docs {
		data, err := encodeDocument(doc)
		if err != nil {
			return nil, fmt.Errorf("encode %s: %w", name, err)
		}
		files[name] = data
	}
	if p.Connector.Auth.Type == "sign" || p.Connector.Auth.Session.Apply.Sign != nil {
		if err := preserveSignOrder(files, p); err != nil {
			return nil, err
		}
	}
	r.DatasetCandidates = nil
	for _, op := range p.Operations {
		if op.Kind == "readonly" {
			r.DatasetCandidates = append(r.DatasetCandidates, op.ID)
		}
	}
	sort.Strings(r.DatasetCandidates)
	if r.Converter != "flocks" {
		files["CONVERSION_REPORT.md"] = []byte(r.Markdown())
		data, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return nil, err
		}
		files["conversion-report.json"] = append(data, '\n')
	} else {
		delete(files, "CONVERSION_REPORT.md")
		delete(files, "conversion-report.json")
		delete(files, "manual-diff.json")
	}
	loaded, validation := pkgspec.FromFiles(files)
	if len(validation.Errors) > 0 {
		return nil, fmt.Errorf("converted package validation failed: %s", validation.String())
	}
	tested := pkgtest.Run(ctx, loaded, "")
	if !tested.Success {
		return nil, fmt.Errorf("converted package offline tests failed: %+v", tested.Cases)
	}
	return loaded, nil
}

func generatedFile(name string) bool {
	return name == "package.yaml" || name == "connector.yaml" || name == "tests/probe.yaml" || strings.HasPrefix(name, "operations/") || strings.HasPrefix(name, "tests/cases/")
}

func encodeDocument(v any) ([]byte, error) {
	raw, err := json.Marshal(documentValue(reflect.ValueOf(v)))
	if err != nil {
		return nil, err
	}
	var doc any
	if err = json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	stripUnusedAuth(doc)

	raw, err = json.MarshalIndent(doc, "", "  ")
	return append(raw, '\n'), err
}

func stripUnusedAuth(doc any) {
	object, ok := doc.(map[string]any)
	if !ok {
		return
	}
	auth, ok := object["auth"].(map[string]any)
	if !ok {
		return
	}
	for _, kind := range []string{"basic", "bearer", "apikey", "session", "sign"} {
		if auth["type"] != kind {
			delete(auth, kind)
		}
	}
}

func copyFields(destination, source map[string]any) {
	for key, item := range source {
		destination[key] = item
	}
}

// Omit absent typed fields without rewriting user schema defaults or JSON values.
func documentValue(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		return documentValue(v.Elem())
	}
	switch v.Kind() {
	case reflect.Struct:
		return structValue(v)
	case reflect.Map:
		result := map[string]any{}
		for _, key := range v.MapKeys() {
			result[key.String()] = documentValue(v.MapIndex(key))
		}
		return result
	case reflect.Slice, reflect.Array:
		result := make([]any, v.Len())
		for i := range result {
			result[i] = documentValue(v.Index(i))
		}
		return result
	default:
		return v.Interface()
	}
}

func structValue(v reflect.Value) map[string]any {
	result := map[string]any{}
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		value := v.Field(i)
		if name == "-" {
			continue
		}
		if field.Anonymous {
			copyFields(result, structValue(value))
			continue
		}
		if name == "" {
			name = field.Name
		}
		if absent(value) || (strings.Contains(field.Tag.Get("json"), ",omitempty") && value.IsZero()) {
			continue
		}
		result[name] = documentValue(value)
	}
	if request, ok := v.Interface().(pkgspec.Request); ok && request.Present["body"] {
		result["body"] = request.Body
	}
	return result
}

func absent(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.Len() == 0
	case reflect.Map, reflect.Slice, reflect.Interface, reflect.Pointer:
		return v.IsNil()
	}
	return false
}

func preserveSignOrder(files map[string][]byte, p *pkgspec.Package) error {
	var doc map[string]any
	if err := json.Unmarshal(files["connector.yaml"], &doc); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteByte('{')
	vars := p.Connector.Auth.Sign.Vars
	if sign := p.Connector.Auth.Session.Apply.Sign; sign != nil {
		vars = sign.Vars
	}
	for i, v := range vars {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(v.Name)
		value, _ := json.Marshal(v.Expr)
		b.Write(k)
		b.WriteByte(':')
		b.Write(value)
	}
	b.WriteByte('}')
	auth := doc["auth"].(map[string]any)
	if p.Connector.Auth.Session.Apply.Sign != nil {
		auth = auth["session"].(map[string]any)["apply"].(map[string]any)
	}
	auth["sign"].(map[string]any)["vars"] = json.RawMessage(b.String())
	raw, err := json.MarshalIndent(doc, "", "  ")
	files["connector.yaml"] = append(raw, '\n')
	return err
}

// Write commits only a fully validated, offline-tested package. Force replacement
// preserves the old directory if conversion, staging, or final rename fails.
func Write(ctx context.Context, p *pkgspec.Package, r *Report, out string, force bool) error {
	absolute, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if out == "" || absolute == filepath.VolumeName(absolute)+string(filepath.Separator) {
		return fmt.Errorf("a package output directory is required")
	}
	if info, err := os.Lstat(absolute); err == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return fmt.Errorf("output is not a regular directory")
	}
	loaded, err := Finalize(ctx, p, r)
	if err != nil {
		return err
	}
	if r.Converter == "flocks" {
		return writeOutput(ctx, absolute, force, func(stage string) error { return writeFiles(stage, loaded.Files) })
	}
	manual, err := manualFiles(absolute)
	if err != nil {
		return err
	}
	if len(manual) > 0 {
		combined := map[string][]byte{}
		for name, data := range loaded.Files {
			combined["upstream/"+name] = data
		}
		for name, data := range manual {
			combined[name] = data
		}
		effective, validation := pkgspec.FromFiles(combined)
		if len(validation.Errors) > 0 {
			return fmt.Errorf("effective package validation failed: %s", validation.String())
		}
		if tested := pkgtest.Run(ctx, effective, ""); !tested.Success {
			return fmt.Errorf("effective package offline tests failed: %+v", tested.Cases)
		}
	}
	diff, err := pkgspec.LayerDifferences(loaded.Files, manual)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(diff, "", "  ")
	if err != nil {
		return err
	}
	return writeOutput(ctx, filepath.Join(absolute, "upstream"), force, func(stage string) error {
		if err := writeFiles(stage, loaded.Files); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(stage, "manual-diff.json"), append(data, '\n'), 0600)
	})
}

func manualFiles(root string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if os.IsNotExist(err) && path == root {
			return nil
		}
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name == "upstream" || strings.HasPrefix(name, ".secfabric-convert-") {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink in manual layer")
		}
		if len(files) >= pkgspec.MaxFiles {
			return fmt.Errorf("manual layer file count limit exceeded")
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, pkgspec.MaxFileBytes+1))
		if err != nil {
			return err
		}
		if int64(len(data)) > pkgspec.MaxFileBytes {
			return fmt.Errorf("manual layer file size limit exceeded")
		}
		files[filepath.ToSlash(name)] = data
		return nil
	})
	return files, err
}

func writeOutput(ctx context.Context, out string, force bool, build func(string) error) error {
	absolute, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if out == "" || absolute == filepath.VolumeName(absolute)+string(filepath.Separator) {
		return fmt.Errorf("a package output directory is required")
	}
	info, err := os.Lstat(absolute)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if exists && (!force || !info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return fmt.Errorf("output exists or is not a regular directory: %s", out)
	}
	if err = os.MkdirAll(filepath.Dir(absolute), 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(absolute), ".secfabric-convert-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err = build(stage); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	current, currentErr := os.Lstat(absolute)
	if !exists && currentErr == nil {
		return fmt.Errorf("output appeared while converting")
	}
	if exists && (currentErr != nil || !os.SameFile(info, current)) {
		return fmt.Errorf("output changed while converting")
	}
	return publishDirectory(stage, absolute, exists)
}

func publishDirectory(stage, destination string, replace bool) error {
	backup := ""
	if replace {
		backup = stage + "-previous"
		if err := os.Rename(destination, backup); err != nil {
			return err
		}
	}
	if err := os.Rename(stage, destination); err != nil {
		return restorePrevious(backup, destination, err)
	}

	if backup != "" {
		return os.RemoveAll(backup)
	}
	return nil
}

func writeFiles(root string, files map[string][]byte) error {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		destination := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(destination, files[name], 0600); err != nil {
			return err
		}
	}
	return nil
}

func restorePrevious(backup, destination string, installErr error) error {
	if backup == "" {
		return installErr
	}
	if err := os.Rename(backup, destination); err != nil {
		return fmt.Errorf("install failed: %v; restore failed: %v (previous output at %s)", installErr, err, backup)
	}
	return installErr
}

// Conversion suggestions are never human-confirmed. Sensitive generated cases
// verify refusal before authentication instead of exposing credentials.
func prepareInterfaces(p *pkgspec.Package) {
	if len(p.Interfaces) == 0 {
		p.Interfaces = pkgspec.SuggestInterfaces(p)
	}
	for i := range p.Cases {
		if !p.IsHidden(p.Cases[i].Operation) {
			continue
		}
		p.Cases[i].Mock = []pkgspec.MockRule{}
		p.Cases[i].Expect = pkgspec.Expect{Success: false, Code: "SF_OPERATION_NOT_FOUND"}
	}
}
