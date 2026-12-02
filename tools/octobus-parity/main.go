// octobus-parity compares locally recorded device requests and full JSON outputs.
package main

import (
	"context"
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/pkgspec"
)

type RunReport struct {
	AllMappedRequestsEqual   bool                         `json:"allMappedRequestsEqual"`
	Verification             string                       `json:"verification"`
	ReferencePreparation     map[string]map[string]string `json:"referencePreparation,omitempty"`
	Rules                    []Rule                       `json:"rules"`
	Coverage                 []OperationCoverage          `json:"coverage"`
	AllMappedOperationsEqual bool                         `json:"allMappedOperationsEqual"`
	Status                   string                       `json:"status"`
	ReferenceCommit          string                       `json:"referenceCommit"`
	ReferenceUnchanged       bool                         `json:"referenceUnchanged"`
	ReferenceDigestBefore    string                       `json:"referenceDigestBefore"`
	ReferenceDigestAfter     string                       `json:"referenceDigestAfter"`
	ReferenceToolchain       string                       `json:"referenceToolchain,omitempty"`
	Toolchain                string                       `json:"toolchain"`
	CreatedAt                string                       `json:"createdAt"`
	Cases                    []CaseResult                 `json:"cases"`
}

func validateReferenceCommit(commit string, cases []Case) error {
	pattern := regexp.MustCompile(`^octobus@([0-9a-f]{7,40}):services/[^#]+#[^#]+$`)
	for _, c := range cases {
		if c.ReferenceUnavailable != "" {
			continue
		}
		match := pattern.FindStringSubmatch(c.SourceRef)
		if len(match) != 2 || !strings.HasPrefix(commit, match[1]) {
			return fmt.Errorf("case sourceRef does not match reference commit")
		}
	}
	return nil
}

func main() {
	logs := flag.String("logs", ".cache/parity", "directory for local build and gateway logs")
	reassess := flag.Bool("reassess", false, "Reassess existing local reports and update catalog verification without calling a reference")
	prepare := flag.Bool("prepare-deps", false, "Download exact fixture runtime dependencies with npm; do not run reference processes")
	cache := flag.String("npm-cache", filepath.Join(os.TempDir(), "secfabric-parity-npm-cache"), "dedicated npm cache shared by explicit preparation and offline reference execution")
	flag.Parse()
	cachePath, err := filepath.Abs(*cache)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := os.Setenv("npm_config_cache", cachePath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *prepare && *reassess {
		fmt.Fprintln(os.Stderr, "prepare-deps and reassess are separate operations")
		os.Exit(2)
	}
	if *prepare {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		if err := prepareDependencyCache(ctx, flag.Args(), cachePath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *reassess {
		if err := reassessReports(flag.Args()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if os.Getenv("OCTOBUS_REFERENCE") == "" || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "set OCTOBUS_REFERENCE; supply one or more package directories")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if err := runParity(ctx, os.Getenv("OCTOBUS_REFERENCE"), flag.Args(), *logs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// parityWorkspace follows the caller's batch TMPDIR, including allocation errors.
func parityWorkspace() (string, error) { return os.MkdirTemp("", "secfabric-octobus-") }

func runParity(ctx context.Context, reference string, packages []string, logDir string) error {
	work, err := parityWorkspace()
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return err
	}
	before, err := referenceDigest(reference)
	if err != nil {
		return err
	}
	suites := map[string][]Case{}
	allCases := []Case{}
	for _, directory := range packages {
		cases, err := loadCases(directory)
		if err != nil {
			return err
		}
		suites[directory] = cases
		allCases = append(allCases, cases...)
	}
	commit, _ := exec.CommandContext(ctx, "git", "--no-optional-locks", "-C", reference, "rev-parse", "HEAD").Output()
	binary, buildErr := buildReference(ctx, reference, work)
	referenceToolchain := ""
	if buildErr == nil {
		info, err := buildinfo.ReadFile(binary)
		if err != nil {
			buildErr = fmt.Errorf("read reference build identity: %w", err)
		} else {
			referenceToolchain = info.GoVersion
		}
	}
	if buildErr == nil {
		for _, cases := range suites {
			if err := validateReferenceCommit(strings.TrimSpace(string(commit)), cases); err != nil {
				buildErr = err
				break
			}
		}
	}
	var preparation map[string]map[string]string
	if buildErr == nil {
		preparation, buildErr = prepareReferenceDependencies(work, allCases)
	}
	if buildErr == nil {
		buildErr = buildReferenceWorkspaces(ctx, work, preparation)
	}
	var server *gateway
	if buildErr == nil {
		server, buildErr = startGateway(ctx, binary, work, allCases)
	}
	reports := map[string]RunReport{}
	for _, directory := range packages {
		reports[directory] = runSuite(ctx, server, directory, suites[directory], buildErr)
	}
	if server != nil {
		server.close()
	}
	if err := copyRuntimeLogs(work, logDir, allCases); err != nil {
		return err
	}
	after, digestErr := referenceDigest(reference)
	for _, name := range []string{"build.log", "gateway.log"} {
		if data, err := os.ReadFile(filepath.Join(work, name)); err == nil {
			if err := os.WriteFile(filepath.Join(logDir, name), redactLog(data, allCases), 0600); err != nil {
				return err
			}
		}
	}
	roots := localRoots(map[string]string{work: "$PARITY_WORK", reference: "$OCTOBUS_REFERENCE"})
	var failures []error
	for _, directory := range packages {
		report := reports[directory]
		report.ReferencePreparation = preparation
		report.ReferenceCommit = strings.TrimSpace(string(commit))
		report.Toolchain = runtime.Version()
		report.ReferenceToolchain = referenceToolchain
		report.ReferenceDigestBefore = before
		report.ReferenceDigestAfter = after
		report.ReferenceUnchanged = digestErr == nil && before == after
		if p, validation := pkgspec.Load(directory); len(validation.Errors) == 0 {
			assessRequests(p, &report)
		}
		report.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		if !report.ReferenceUnchanged {
			report.Status = "error"
			failures = append(failures, errors.New("reference checkout changed during parity run"))
		}
		if err := writeReport(filepath.Join(directory, "tests", "parity", "report.json"), report, allCases, roots); err != nil {
			return err
		}
		if report.Status != "passed" {
			failures = append(failures, fmt.Errorf("%s: %s", filepath.Base(directory), report.Status))
		}
	}
	return errors.Join(failures...)
}

func runSuite(ctx context.Context, server *gateway, directory string, cases []Case, blocked error) RunReport {
	report := RunReport{Status: "passed", Cases: []CaseResult{}}
	rules, profileErr := loadProfile(directory)
	report.Rules = rules
	if profileErr != nil {
		blocked = profileErr
	}
	if blocked != nil {
		report.Status = "blocked"
		for _, c := range cases {
			report.Cases = append(report.Cases, CaseResult{Operation: c.SFP.Operation, Name: c.Name, SourceRef: c.SourceRef, Note: c.Note, Status: "blocked", Error: blocked.Error(), Masks: c.Masks, Differences: []Difference{}})
		}
		return report
	}
	p, validation := pkgspec.Load(directory)
	for index, c := range cases {
		result := CaseResult{Operation: c.SFP.Operation, Name: c.Name, SourceRef: c.SourceRef, Note: c.Note, Status: "error", Differences: []Difference{}}
		if len(validation.Errors) > 0 {
			result.Error = fmt.Sprintf("package validation: %v", validation.Errors)
		} else {
			result = runCase(ctx, p, c, server.invoker(c, index))
		}
		report.Cases = append(report.Cases, result)
		if result.Status != "passed" {
			report.Status = "failed"
		}
	}
	if p != nil {
		report.Coverage, report.AllMappedOperationsEqual = mappedCoverage(p, report.Cases)
		if !report.AllMappedOperationsEqual {
			report.Status = "failed"
		}
	}
	return report
}

func (g *gateway) invoker(c Case, index int) ReferenceInvoker {
	return func(ctx context.Context, upstream string) (any, error) {
		service := referenceServiceID(c.Reference.Service)
		persistent, err := referenceNeedsStop(g.work, c.Reference.Service)
		if err != nil {
			return nil, err
		}
		if err := g.cli(ctx, "service", "import", service, g.referenceSource(c.Reference.Service), "--offline"); err != nil {
			return nil, err
		}
		c.encodeInput, err = loadReferenceInputEncoder(g.work, service)
		if err != nil {
			return nil, err
		}
		instance := g.instanceName(service, index)
		config, err := referenceConfig(c.Reference, upstream)
		if err != nil {
			return nil, err
		}
		configPath := filepath.Join(g.work, instance+"-config.json")
		secretPath := filepath.Join(g.work, instance+"-secret.json")
		if err := writeJSONFile(configPath, config); err != nil {
			return nil, err
		}
		if err := writeJSONFile(secretPath, c.Reference.Secret); err != nil {
			return nil, err
		}
		if persistent {
			defer func() {
				stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				_ = g.cli(stopCtx, "instance", "stop", instance)
			}()
		}
		if err := g.cli(ctx, "instance", "create", instance, "--service", service, "--config", configPath, "--secret", secretPath); err != nil {
			return nil, err
		}
		capset := instance
		if err := g.cli(ctx, "capset", "create", capset); err != nil {
			return nil, err
		}
		if err := g.cli(ctx, "capset", "add-instance", capset, instance); err != nil {
			return nil, err
		}
		base := "http://" + g.address + "/capsets/" + capset + "/connect/" + instance + "/"
		return invokeReferenceSteps(ctx, c, base, upstream)
	}
}

func writeJSONFile(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0600)
}

func loadCases(directory string) ([]Case, error) {
	paths, err := filepath.Glob(filepath.Join(directory, "tests", "parity", "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	rules, err := loadProfile(directory)
	if err != nil {
		return nil, err
	}
	cases := []Case{}
	for _, path := range paths {
		if filepath.Base(path) == "report.json" {
			continue
		}
		c, err := readCase(path)
		if err != nil {
			return nil, err
		}
		c.Rules = rulesForOperation(rules, c.SFP.Operation)
		cases = append(cases, c)
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("package has no parity cases")
	}
	return cases, nil
}

func readCase(path string) (Case, error) {
	c := Case{session: &referenceSession{}}
	file, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer file.Close()
	decoder := json.NewDecoder(io.LimitReader(file, 2<<20))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&c); err != nil {
		return c, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return c, fmt.Errorf("case must contain one JSON document")
	}
	name := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	if c.Name == "" || c.SourceRef == "" || c.SFP.Operation == "" {
		return c, fmt.Errorf("case requires name, sourceRef and operation")
	}
	if c.ReferenceUnavailable != "" {
		if strings.TrimSpace(c.ReferenceUnavailable) == "" || c.Reference.Service != "" || c.Reference.Method != "" || len(c.Reference.Setup) > 0 {
			return c, fmt.Errorf("unavailable case must explain missing reference and cannot declare a callable reference")
		}
		return c, nil
	}
	if err := validateDependencies(c.Reference); err != nil {
		return c, err
	}
	if err := validateEndpointBindings(c.Reference); err != nil {
		return c, err
	}
	if !name.MatchString(c.Reference.Service) || len(c.Upstream) == 0 {
		return c, fmt.Errorf("case requires name, sourceRef, safe service, operation and upstream routes")
	}
	methods := []string{c.Reference.Method}
	for _, setup := range c.Reference.Setup {
		methods = append(methods, setup.Method)
	}
	for _, method := range methods {
		parts := strings.Split(method, "/")
		if len(parts) != 2 || !name.MatchString(parts[0]) || !name.MatchString(parts[1]) {
			return c, fmt.Errorf("invalid Connect method")
		}
	}
	return c, nil
}

// referenceInput fills an explicitly declared local endpoint in request-shaped
// RPCs. It never rewrites business fields or alters the stored fixture.
func referenceInput(input map[string]any, upstream string) map[string]any {
	result := copyMap(input)
	for _, key := range []string{"endpoint", "restBaseUrl", "baseUrl", "host", "base_url"} {
		if result[key] == "$upstream" {
			result[key] = upstream
		}
	}
	return result
}
