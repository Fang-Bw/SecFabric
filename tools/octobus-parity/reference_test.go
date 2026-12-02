package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReferenceCopyLeavesSourceUntouchedAndRejectsLinks(t *testing.T) {
	source := t.TempDir()
	destination := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(source, "fact.txt"), []byte("independent test data"), 0600))
	require.NoError(t, copyReference(source, destination))
	value, err := os.ReadFile(filepath.Join(destination, "fact.txt"))
	require.NoError(t, err)
	require.Equal(t, "independent test data", string(value))
	require.NoError(t, os.WriteFile(filepath.Join(destination, "fact.txt"), []byte("changed in copy"), 0600))
	value, err = os.ReadFile(filepath.Join(source, "fact.txt"))
	require.NoError(t, err)
	require.Equal(t, "independent test data", string(value))
	require.NoError(t, os.Symlink(filepath.Join(source, "fact.txt"), filepath.Join(source, "link")))
	require.ErrorContains(t, copyReference(source, t.TempDir()), "symlink")
}

func TestReferenceBuildFailureNeverBecomesSuccess(t *testing.T) {
	source := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(source, "go.mod"), []byte("module independent.invalid/parityfixture\n\ngo 99.0.0\n"), 0600))
	work := t.TempDir()
	_, err := buildReference(context.Background(), source, work)
	require.ErrorContains(t, err, "reference build failed")
	value, readErr := os.ReadFile(filepath.Join(work, "build.log"))
	require.NoError(t, readErr)
	require.Contains(t, string(value), "GOTOOLCHAIN=local")
	value, readErr = os.ReadFile(filepath.Join(source, "go.mod"))
	require.NoError(t, readErr)
	require.Contains(t, string(value), "go 99.0.0")
}

func TestReferenceBuildUsesExplicitCompilerAndIsolatedEnvironment(t *testing.T) {
	source, work := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(source, "cmd", "octobus"), 0700))
	require.NoError(t, os.WriteFile(filepath.Join(source, "go.mod"), []byte("module independent.invalid/parityfixture\n\ngo 1.24.0\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(source, "cmd", "octobus", "main.go"), []byte("package main\nfunc main() {}\n"), 0600))
	compiler, err := exec.LookPath("go")
	require.NoError(t, err)
	wrapper := filepath.Join(t.TempDir(), "reference-go")
	marker := filepath.Join(work, "compiler-environment")
	script := "#!/bin/sh\nprintf '%s\\n' \"$GOROOT\" \"$GOTOOLCHAIN\" \"$GOWORK\" \"$PWD\" > \"$PARITY_TEST_MARKER\"\nexec \"$PARITY_TEST_COMPILER\" \"$@\"\n"
	require.NoError(t, os.WriteFile(wrapper, []byte(script), 0700))
	t.Setenv("PARITY_TEST_MARKER", marker)
	t.Setenv("PARITY_TEST_COMPILER", compiler)
	t.Setenv("OCTOBUS_GO", wrapper)
	t.Setenv("OCTOBUS_GOROOT", runtime.GOROOT())
	t.Setenv("GOROOT", filepath.Join(work, "wrong-parent-root"))
	t.Setenv("GOTOOLCHAIN", "auto")
	t.Setenv("GOWORK", filepath.Join(work, "wrong-parent-work"))
	before, err := referenceDigest(source)
	require.NoError(t, err)
	binary, err := buildReference(context.Background(), source, work)
	require.NoError(t, err)
	require.FileExists(t, binary)
	recorded, err := os.ReadFile(marker)
	require.NoError(t, err)
	copiedPath, err := filepath.EvalSymlinks(filepath.Join(work, "reference"))
	require.NoError(t, err)
	require.Equal(t, strings.Join([]string{runtime.GOROOT(), "local", "off", copiedPath, ""}, "\n"), string(recorded))
	require.Equal(t, filepath.Join(work, "wrong-parent-root"), os.Getenv("GOROOT"))
	after, err := referenceDigest(source)
	require.NoError(t, err)
	require.Equal(t, before, after)
}

func TestReferenceInstanceNamesDoNotCollideAcrossSuites(t *testing.T) {
	g := &gateway{}
	first := g.instanceName("same-service", 0)
	second := g.instanceName("same-service", 0)
	require.NotEqual(t, first, second, "two package suites can share a service and local case index")
}

func TestInstanceNameFitsReferenceIdentifierContract(t *testing.T) {
	g := &gateway{}
	name := g.instanceName("parity-huorong__endpoint-security-management-system_v2-0-19-3", 0)
	require.LessOrEqual(t, len(name), 63)
	require.Regexp(t, `^[a-zA-Z][a-zA-Z0-9_-]{0,62}$`, name)
	require.NotEqual(t, name, g.instanceName("other-service", 0))
}

func TestReferenceServiceIDFitsContractForDottedAndLongDirectories(t *testing.T) {
	contract := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,62}$`)
	require.Equal(t, "parity-huorong__edr", referenceServiceID("huorong__edr"))
	dotted := referenceServiceID("qianxin__skyeye_v3.0.14.0")
	require.Regexp(t, contract, dotted)
	require.NotEqual(t, dotted, referenceServiceID("qianxin__skyeye_v3-0-14-0"), "sanitized names must not collide with existing ones")
	long := referenceServiceID(strings.Repeat("vendor__", 12) + "v1.2")
	require.Regexp(t, contract, long)
	require.NotEqual(t, long, referenceServiceID(strings.Repeat("vendor__", 12)+"v1-2"))
}
