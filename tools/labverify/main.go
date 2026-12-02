// labverify runs reviewed ITSM packages through a real isolated secfabric binary.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkglive"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type repeat []string

func (r *repeat) String() string     { return "(private values omitted)" }
func (r *repeat) Set(s string) error { *r = append(*r, s); return nil }

type target struct {
	id, version, env, path string
	p                      *pkgspec.Package
	device                 executor.Device
	create                 map[string]any
}

var versionPattern = regexp.MustCompile(`^[0-9]+(?:\.[0-9A-Za-z-]+){1,5}$`)

func loadTarget(raw string, guard *outbound, inputs map[string]map[string]any) (target, error) {
	parts := strings.SplitN(raw, ",", 3)
	if len(parts) != 3 || !versionPattern.MatchString(parts[1]) {
		return target{}, errors.New("target must be package,product-version,private-env-file")
	}
	id := parts[0]
	if id != "glpi-v11" && id != "itop-itsm-v3" && id != "zentao-v1" && id != "blueking-itsm" {
		return target{}, errors.New("unsupported laboratory package")
	}
	t := target{id: id, version: parts[1], env: parts[2], path: "packages/itsm/" + id, create: inputs[id]}
	p, validation := pkgspec.Load(t.path)
	if len(validation.Errors) > 0 {
		return t, errors.New("package validation failed")
	}
	t.p = p
	if p.Connector.HTTP.BaseURL != "${config.base_url}" {
		return t, errors.New("laboratory requires the configured base URL")
	}
	d, err := pkglive.ReadEnvironment(t.env)
	if err != nil {
		return t, err
	}
	base, _ := d.Config["base_url"].(string)
	if !guard.allowed(base) {
		return t, errors.New("device origin is not explicitly allowed")
	}
	t.device, err = pkglive.PrepareDevice(p, d)
	return t, err
}
func readInputs(path string) (map[string]map[string]any, error) {
	values := map[string]map[string]any{}
	if path == "" {
		return values, nil
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("input file must be private")
	}
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, &values) != nil {
		return nil, errors.New("invalid private input file")
	}
	return values, nil
}
func run(ctx context.Context, binary, output, inputFile, cmdb string, origins, rawTargets []string) error {
	guard, err := newOutbound(origins)
	if err != nil {
		return err
	}
	defer guard.transport.CloseIdleConnections()
	inputs, err := readInputs(inputFile)
	if err != nil {
		return err
	}
	targets := []target{}
	seen := map[string]bool{}
	for _, raw := range rawTargets {
		t, err := loadTarget(raw, guard, inputs)
		if err != nil {
			return err
		}
		if seen[t.id] {
			return errors.New("duplicate target")
		}
		seen[t.id] = true
		targets = append(targets, t)
	}
	if len(targets) == 0 && cmdb == "" {
		return errors.New("at least one explicit target is required")
	}
	binary, err = filepath.Abs(binary)
	if err != nil {
		return errors.New("invalid binary path")
	}
	report := labReport{Packages: []packageResult{}}
	if cmdb != "" {
		partial, err := runCMDB(ctx, guard, cmdb)
		if err != nil {
			return err
		}
		report.Partial = append(report.Partial, partial)
	}
	for _, t := range targets {
		rt, err := start(ctx, binary, guard)
		if err != nil {
			return err
		}
		row := t.result()
		if err := rt.login(ctx); err != nil {
			row.Setup, row.Reason = "failed", "login_failed"
			fmt.Println("Local bootstrap:", err)
		} else if err := rt.install(ctx, t.path); err != nil {
			row.Setup, row.Reason = "failed", "package_import_failed"
			fmt.Println("Local package import:", err)
		} else {
			l := lifecycle{api: rt, target: t}
			row = l.run(ctx, binary)
		}
		rt.close()
		row = fillMissing(t.p, row)
		report.Packages = append(report.Packages, row)
		if err = saveEvidence(t, row); err != nil {
			return errors.New("cannot write value-free binding evidence")
		}
		if err = report.write(output); err != nil {
			return errors.New("cannot write value-free reports")
		}
		fmt.Printf("%s: setup=%s readonly=%s cleanup=%s\n", t.id, row.Setup, row.Readonly, row.Cleanup)
	}
	for _, id := range []string{"glpi-v11", "itop-itsm-v3", "zentao-v1", "blueking-itsm"} {
		if !seen[id] {
			report.Packages = append(report.Packages, unavailable(id, "instance_unavailable"))
		}
	}
	if report.write(output) != nil {
		return errors.New("cannot write value-free reports")
	}
	for _, p := range report.Packages {
		if p.Reason == "instance_unavailable" {
			continue
		}
		if p.Setup != "ok" || p.Readonly == "failed" || p.Cleanup == "failed" || p.Cleanup == "unknown" {
			return errors.New("laboratory checks failed; see value-free report")
		}
		for _, c := range p.Capabilities {
			if c.Plan != "ok" || c.Apply != "ok" || c.Verify != "ok" || c.Rollback == "failed" {
				return errors.New("laboratory checks failed; see value-free report")
			}
		}
	}
	for _, p := range report.Partial {
		if !p.Evidence.Success {
			return errors.New("partial CMDB checks failed; see value-free report")
		}
	}
	return nil
}
func main() {
	var origins, targets repeat
	flag.Var(&origins, "allow-origin", "Allowed literal-IP HTTP origin (repeat; mandatory)")
	flag.Var(&targets, "target", "package,product-version,private-env-file (repeat)")
	binary := flag.String("binary", "bin/secfabric", "Real binary")
	output := flag.String("output", "docs/catalog", "Value-free report directory")
	cmdb := flag.String("cmdb-target", "", "CMDB partial verification: product-version,private-env-file")
	inputs := flag.String("inputs", "", "Private JSON create inputs, keyed by package")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *binary, *output, *inputs, *cmdb, origins, targets); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
