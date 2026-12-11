package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/JimWen/secfabric/internal/pkgtest"
	"github.com/spf13/cobra"
	"sigs.k8s.io/yaml"
)

var validCaptureCaseName = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func packageCaptureCommand() *cobra.Command {
	var opts pkgDebugOptions
	var caseName string
	var write bool

	command := &cobra.Command{
		Use:   "capture <dir>",
		Short: "Capture sanitized offline test fixture YAML from a readonly operation response",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.pkgDir = args[0]
			if !validCaptureCaseName.MatchString(caseName) {
				return fmt.Errorf("invalid --case-name %q (must match ^[a-zA-Z0-9_-]+$)", caseName)
			}
			p, op, usedInput, res, err := executeDebugOperation(cmd.Context(), opts)
			if err != nil {
				return err
			}

			tc := pkgspec.TestCase{
				Name:   caseName,
				Tags:   []string{"captured"},
				Config: safeStubConfig(p),
				Secret: safeStubSecrets(p),
			}
			if opts.datasetID != "" {
				ds, ok := p.Dataset(opts.datasetID)
				if !ok {
					return fmt.Errorf("dataset %q not found in package", opts.datasetID)
				}
				normRows, mapErrs := previewDatasetNormalization(cmd.Context(), ds, res.Items)
				if len(mapErrs) > 0 {
					return fmt.Errorf("dataset normalization failed during capture: %s", mapErrs[0])
				}
				sanitizedRows := make([]map[string]any, 0, len(normRows))
				for _, r := range normRows {
					sanitizedRows = append(sanitizedRows, pkgtest.SanitizeFixtureMap(r))
				}
				tc.Dataset = opts.datasetID
				tc.Input = pkgtest.SanitizeFixtureMap(usedInput)
				tc.Expect = pkgspec.Expect{
					Success: true,
					Rows:    sanitizedRows,
				}
			} else {
				sanitizedInput := pkgtest.SanitizeFixtureMap(usedInput)
				tc.Operation = op.ID
				tc.Input = sanitizedInput
				tc.Expect = pkgspec.Expect{
					Success: true,
					Assert:  fmt.Sprintf("result.status == %d", res.Status),
				}
			}

			doc := struct {
				Cases []pkgspec.TestCase `json:"cases"`
			}{Cases: []pkgspec.TestCase{tc}}
			yamlBytes, err := yaml.Marshal(doc)
			if err != nil {
				return err
			}

			if write {
				casesDir, dirErr := resolvePackageCasesDir(opts.pkgDir)
				if dirErr != nil {
					return dirErr
				}
				target := filepath.Join(casesDir, "captured_"+caseName+".yaml")
				if writeErr := os.WriteFile(target, yamlBytes, 0644); writeErr != nil {
					return writeErr
				}
			}

			cmd.Print(string(yamlBytes))
			return nil
		},
	}

	command.Flags().StringVar(&opts.opID, "op", "", "Readonly operation ID to invoke (required)")
	command.Flags().StringVar(&caseName, "case-name", "", "Captured test case name (required, ^[a-zA-Z0-9_-]+$)")
	command.Flags().StringVar(&opts.mockCase, "mock-case", "", "Offline test case name supplying mock responses")
	command.Flags().StringVar(&opts.envFile, "env-file", "", "Private local device environment file (JSON/YAML)")
	command.Flags().StringVar(&opts.configFile, "config", "", "Optional config override JSON/YAML file when using --env-file")
	command.Flags().StringVar(&opts.datasetID, "dataset", "", "Optional dataset ID to emit normalized expect.rows")
	command.Flags().StringVar(&opts.inputJSON, "input", "", "Optional JSON object overriding operation input")
	command.Flags().BoolVar(&write, "write", false, "Write captured case YAML under <dir>/tests/cases/")
	_ = command.MarkFlagRequired("op")
	_ = command.MarkFlagRequired("case-name")
	return command
}

func safeStubConfig(p *pkgspec.Package) map[string]any {
	out := map[string]any{}
	props, _ := p.Connector.Credentials["properties"].(map[string]any)
	for k, rawProp := range props {
		prop, _ := rawProp.(map[string]any)
		if prop["x-sf-secret"] == true {
			continue
		}
		if def, ok := prop["default"]; ok {
			out[k] = pkgtest.SanitizeFixtureValue(k, def)
			continue
		}
		if p.Connector.Transport == "sql" {
			switch k {
			case "host":
				out[k] = "127.0.0.1"
			case "database":
				out[k] = "sample_dw"
			case "username":
				out[k] = "readonly_user"
			}
		}
	}
	return out
}

func safeStubSecrets(p *pkgspec.Package) map[string]any {
	out := map[string]any{}
	props, _ := p.Connector.Credentials["properties"].(map[string]any)
	for k, rawProp := range props {
		prop, _ := rawProp.(map[string]any)
		if prop["x-sf-secret"] == true {
			out[k] = "fake-captured-" + k
		}
	}
	return out
}
