package openapi

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "rewrite converter goldens")

func TestOpenAPIGolden(t *testing.T) {
	p, r, err := (Converter{}).Convert(context.Background(), convert.Source{Path: "testdata/api.yaml"}, convert.Options{Name: "demo-firewall", Vendor: "demo", Product: "firewall"})
	require.NoError(t, err)
	require.Equal(t, 3, r.Summary.SourceEntries)
	require.Equal(t, 2, r.Summary.Converted)
	require.Equal(t, 2, r.Summary.GeneratedCases)
	require.Equal(t, 1, r.Summary.Gaps[convert.Auth])
	require.Equal(t, "address.get", p.Operations[0].ID)
	require.Equal(t, "address.get.2", p.Operations[1].ID)
	require.Equal(t, "readonly", p.Operations[0].Kind)
	require.Equal(t, "mutation", p.Operations[1].Kind)
	require.Equal(t, "L2", p.Operations[1].Risk)
	golden(t, "main", p.Files)
}

func TestSecuritySchemes(t *testing.T) {
	for _, tc := range []struct{ name, scheme, auth string }{
		{"basic", `{"type":"http","scheme":"basic"}`, "basic"},
		{"bearer", `{"type":"http","scheme":"bearer"}`, "bearer"},
		{"header", `{"type":"apiKey","in":"header","name":"X-Key"}`, "apikey"},
		{"query", `{"type":"apiKey","in":"query","name":"api_key"}`, "apikey"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := `{"openapi":"3.0.3","info":{"title":"demo","version":"1"},"security":[{"credential":[]}],"components":{"securitySchemes":{"credential":` + tc.scheme + `}},"paths":{"/items":{"get":{"responses":{"200":{"description":"ok"}}}}}}`
			p, _, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Name: "test-api"})
			require.NoError(t, err)
			require.Equal(t, tc.auth, p.Connector.Auth.Type)
			golden(t, tc.name, p.Files)
		})
	}
}

func TestOpenAPI31PreservesJSONSchemaSemantics(t *testing.T) {
	data := `{"openapi":"3.1.0","info":{"title":"demo","version":"1"},"paths":{"/z-health":{"get":{"responses":{"200":{"description":"ok"}}}},"/items":{"post":{"requestBody":{"required":true,"content":{"application/json":{"schema":{"type":"object","required":["value"],"properties":{"value":{"type":["integer","null"],"exclusiveMinimum":2,"examples":[3]}},"unevaluatedProperties":false}}}},"responses":{"200":{"description":"ok"}}}}}}`
	p, _, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Name: "test-api"})
	require.NoError(t, err)
	compiled, err := schema.Compile(p.Operations[0].Input)
	require.NoError(t, err)
	require.NoError(t, compiled.Validate(map[string]any{"body": map[string]any{"value": float64(3)}}))
	require.Error(t, compiled.Validate(map[string]any{"body": map[string]any{"value": float64(2)}}))
	require.Error(t, compiled.Validate(map[string]any{"body": map[string]any{"value": float64(3), "unknown": true}}))
	golden(t, "v31", p.Files)
}

func TestUnsupportedAndUnsafeInputNeverSilentlyConverts(t *testing.T) {
	base := `{"openapi":"3.0.3","info":{"title":"demo","version":"1"},"paths":{"/ok":{"get":{"responses":{"200":{"description":"ok"}}}},"/bad":{"post":OPERATION}}}`
	for _, tc := range []struct{ name, operation, category string }{
		{"multipart", `{"requestBody":{"content":{"multipart/form-data":{"schema":{"type":"object"}}}},"responses":{"200":{"description":"ok"}}}`, convert.Body},
		{"deep-object", `{"parameters":[{"in":"query","name":"filter","style":"deepObject","schema":{"type":"object"}}],"responses":{"200":{"description":"ok"}}}`, convert.Schema},
		{"optional-header", `{"parameters":[{"in":"header","name":"X-Optional","schema":{"type":"string"}}],"responses":{"200":{"description":"ok"}}}`, convert.Schema},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, r, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(strings.Replace(base, "OPERATION", tc.operation, 1))}, convert.Options{Name: "test-api"})
			require.NoError(t, err)
			require.Len(t, p.Operations, 1)
			require.Equal(t, 1, r.Summary.Gaps[tc.category])
			require.Equal(t, 50.0, r.Summary.Coverage)
		})
	}
	for _, ref := range []string{"https://example.invalid/schema.json", "file:///etc/passwd", "other.yaml#/Thing"} {
		operation := `{"requestBody":{"content":{"application/json":{"schema":{"$ref":"` + ref + `"}}}},"responses":{"200":{"description":"ok"}}}`
		_, _, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(strings.Replace(base, "OPERATION", operation, 1))}, convert.Options{Name: "test-api"})
		require.ErrorContains(t, err, "external")
	}
}

func golden(t *testing.T, name string, files map[string][]byte) {
	t.Helper()
	root := filepath.Join("testdata", "golden", name)
	if *update {
		require.NoError(t, os.RemoveAll(root))
		for path, data := range files {
			require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0755))
			require.NoError(t, os.WriteFile(filepath.Join(root, path), data, 0644))
		}
	}
	actual := map[string][]byte{}
	require.NoError(t, filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		actual[filepath.ToSlash(relative)], err = os.ReadFile(path)
		return err
	}))
	require.Equal(t, actual, files)
	var report map[string]any
	require.NoError(t, json.Unmarshal(files["conversion-report.json"], &report))
	require.Contains(t, report, "summary")
}

func TestOperationIDsRemainUniqueWithNaturalSuffixCollisions(t *testing.T) {
	data := `{"openapi":"3.0.3","info":{"title":"demo","version":"1"},"paths":{"/a":{"get":{"operationId":"same","responses":{"200":{"description":"ok"}}}},"/b":{"get":{"operationId":"same","responses":{"200":{"description":"ok"}}}},"/c":{"get":{"operationId":"same.2","responses":{"200":{"description":"ok"}}}}}}`
	p, _, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Name: "test-api"})
	require.NoError(t, err)
	require.Equal(t, "same", p.Operations[0].ID)
	require.Equal(t, "same.2", p.Operations[1].ID)
	require.Equal(t, "same.2.2", p.Operations[2].ID)
}

func TestReferenceSiblingsDoNotWeaken31Constraints(t *testing.T) {
	data := `{"openapi":"3.1.0","info":{"title":"demo","version":"1"},"components":{"schemas":{"Token":{"type":"string","minLength":10,"examples":["long-enough-example"]}}},"paths":{"/ok":{"get":{"responses":{"200":{"description":"ok"}}}},"/write":{"post":{"requestBody":{"required":true,"content":{"application/json":{"schema":{"type":"object","properties":{"token":{"$ref":"#/components/schemas/Token","minLength":1}},"required":["token"]}}}},"responses":{"200":{"description":"ok"}}}}}}`
	p, _, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Name: "test-api"})
	require.NoError(t, err)
	require.Len(t, p.Operations, 2)
	compiled, err := schema.Compile(p.Operations[1].Input)
	require.NoError(t, err)
	require.Error(t, compiled.Validate(map[string]any{"body": map[string]any{"token": "x"}}))
	require.NoError(t, compiled.Validate(map[string]any{"body": map[string]any{"token": "long-enough-example"}}))
}

func TestBooleanSchemaAlternativesNeverPanic(t *testing.T) {
	data := `{"openapi":"3.1.0","info":{"title":"demo","version":"1"},"paths":{"/ok":{"get":{"responses":{"200":{"description":"ok"}}}},"/write":{"post":{"requestBody":{"required":true,"content":{"application/json":{"schema":{"oneOf":[false,{"type":"object"}]}}}},"responses":{"200":{"description":"ok"}}}}}}`
	p, _, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Name: "test-api"})
	require.NoError(t, err)
	require.Len(t, p.Operations, 2)
}

func TestNestedParameterReferencesAndNonLatinIdentifiers(t *testing.T) {
	data := `{"openapi":"3.0.3","info":{"title":"demo","version":"1"},"components":{"parameters":{"First":{"$ref":"#/components/parameters/Second"},"Second":{"in":"query","name":"q","required":true,"schema":{"type":"string"}}}},"paths":{"/a":{"get":{"operationId":"123_create","parameters":[{"$ref":"#/components/parameters/First"}],"responses":{"200":{"description":"ok"}}}},"/b":{"get":{"operationId":"查询","responses":{"200":{"description":"ok"}}}}}}`
	p, r, err := (Converter{}).Convert(context.Background(), convert.Source{Data: []byte(data)}, convert.Options{Name: "test-api"})
	require.NoError(t, err)
	require.Equal(t, 2, r.Summary.Converted)
	require.Equal(t, "123_create", p.Operations[0].ID)
	require.Equal(t, "operation", p.Operations[1].ID)
	require.Contains(t, p.Operations[0].Request.Query, "q")
}
