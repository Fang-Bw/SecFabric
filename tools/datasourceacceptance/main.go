// datasourceacceptance verifies installed data sources through an owned serve's REST API.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sigs.k8s.io/yaml"
	"slices"
	"syscall"
	"time"
)

func main() {
	binary := flag.String("binary", "bin/secfabric", "Current serve binary")
	output := flag.String("output", "docs/catalog", "Report directory")
	browser := flag.Bool("browser", false, "Run catalog-group Chromium inspection on the same instance")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *binary, *output, *browser); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(ctx context.Context, binary, output string, browser bool) (err error) {
	binary, err = filepath.Abs(binary)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "secfabric-r17-datasources-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	fleet, err := inventory(time.Now())
	if err != nil {
		return err
	}
	data, err := os.ReadFile(mockaudit.ExemptionsPath)
	if err != nil {
		return err
	}
	if _, err = mockaudit.ParseExemptions(data, os.DirFS(".")); err != nil {
		return err
	}
	var registry struct {
		Entries []mockaudit.Exemption `json:"entries"`
	}
	if err = yaml.Unmarshal(data, &registry); err != nil {
		return err
	}
	guard := &outbound{hosts: map[string]bool{}}
	proxy, err := localServer(guard)
	if err != nil {
		return err
	}
	defer proxy.Close()
	client, shutdown, err := startServe(ctx, binary, work, proxy.URL)
	if err != nil {
		return err
	}
	a := &acceptance{client: client, outbound: guard, exemptions: registry.Entries}
	defer a.close()
	defer func() { err = errors.Join(err, shutdown()) }()
	if err = client.call(ctx, "POST", "/api/v1/auth/login", map[string]string{"username": "admin", "password": bootstrapPassword}, nil); err != nil {
		return err
	}
	if err = client.call(ctx, "POST", "/api/v1/auth/change-password", map[string]string{"currentPassword": bootstrapPassword, "newPassword": adminPassword}, nil); err != nil {
		return err
	}
	report := Report{SchemaVersion: 1, ExemptionsDigest: fmt.Sprintf("%x", sha256.Sum256(data)), Packages: []PackageResult{}}
	for i := range fleet {
		f := &fleet[i]
		if err = a.setup(ctx, f); err != nil {
			return fmt.Errorf("%s setup: %w", f.Entry.ID, err)
		}
		p := PackageResult{ID: f.Entry.ID, Version: f.Entry.Version, Digest: f.Package.Digest, Group: f.Entry.Group, Vendor: f.Entry.Vendor, DisplayName: f.Entry.DisplayName, DeviceID: f.DeviceID, Mock: f.Entry.Mock, Checks: []Check{{Kind: "install", ID: f.Entry.ID, Status: "ok"}, {Kind: "device", ID: "create", Status: "ok"}}}
		p.Checks = append(p.Checks, a.probe(ctx, *f))
		for _, r := range f.Reads {
			p.Checks = append(p.Checks, a.read(ctx, *f, r))
		}
		report.Packages = append(report.Packages, p)
		for _, c := range p.Checks {
			if c.Status == "gap" || c.Status == "blocked" {
				fmt.Printf("GAP %s %s %s: %s %s\n", p.ID, c.Kind, c.ID, c.Reason, c.ErrorCode)
			}
		}
		fmt.Printf("[%d/%d] %s: %d checks\n", i+1, len(fleet), p.ID, len(p.Checks))
	}
	report.Federation = a.federate(ctx, fleet)
	if err = validateExemptions(report, registry.Entries); err != nil {
		return err
	}
	if err = report.write(output); err != nil {
		return err
	}
	if browser {
		if err = inspectBrowser(ctx, client.origin, work, fleet); err != nil {
			return err
		}
	}
	fmt.Printf("%d packages; %d federation kinds; %d unexplained failures\n", len(fleet), len(report.Federation), report.failures())
	if report.failures() > 0 {
		return fmt.Errorf("datasource acceptance has unexplained failures; inspect generated report")
	}
	return nil
}

type browserSelection struct {
	Group    string `json:"group"`
	Package  string `json:"package"`
	DeviceID int64  `json:"deviceId"`
	Request  any    `json:"request"`
}

func browserSelections(fleet []member) ([]browserSelection, error) {
	selected := []browserSelection{}
	representatives := map[string]string{"security": "qingteng-hids-v5", "cloud": "tencent-csip", "open-source": "wazuh-siem", "operations": "servicenow-cmdb", "intelligence": "nist-nvd-v2", "demo": "demo-hids"}
	for _, f := range fleet {
		if representatives[f.Entry.Group.ID] != f.Entry.ID {
			continue
		}
		for _, r := range f.Reads {
			d, _ := f.Package.Dataset(r.ID)
			if f.Entry.Group.ID == "operations" && !slices.Contains(d.DataTypes, "business") {
				continue
			}
			if r.Kind == "dataset" {
				selected = append(selected, browserSelection{f.Entry.Group.ID, f.Entry.ID, f.DeviceID, dataRequest(f, r)})
				break
			}
		}
	}
	if len(selected) != len(representatives) {
		return nil, fmt.Errorf("all catalog-group UI representatives were not found")
	}

	return selected, nil
}
func inspectBrowser(ctx context.Context, origin, work string, fleet []member) error {
	selected, err := browserSelections(fleet)
	if err != nil {
		return err
	}
	b, err := json.Marshal(map[string]any{"origin": origin, "selections": selected})
	if err != nil {
		return err
	}
	manifest := filepath.Join(work, "ui.json")
	if err = os.WriteFile(manifest, b, 0600); err != nil {
		return err
	}
	command := exec.CommandContext(ctx, "node", "web/e2e-r17/inspect.mjs", manifest)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	return command.Run()
}
