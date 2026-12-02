package cmd

import (
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCLIVersionWritesBuildMetadataToDefaultStdout(t *testing.T) {
	stdoutReader, stdoutWriter, err := os.Pipe()
	require.NoError(t, err)
	defer stdoutReader.Close()
	defer stdoutWriter.Close()
	stderrReader, stderrWriter, err := os.Pipe()
	require.NoError(t, err)
	defer stderrReader.Close()
	defer stderrWriter.Close()
	originalStdout, originalStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdoutWriter, stderrWriter
	defer func() { os.Stdout, os.Stderr = originalStdout, originalStderr }()

	// Do not call SetOut: release and performance scripts use the process's
	// default stdout, which differs from Cobra's default Printf destination.
	root := NewRoot()
	root.SetArgs([]string{"version"})
	require.NoError(t, root.Execute())
	require.NoError(t, stdoutWriter.Close())
	require.NoError(t, stderrWriter.Close())
	out, err := io.ReadAll(stdoutReader)
	require.NoError(t, err)
	diagnostics, err := io.ReadAll(stderrReader)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprintf("secfabric %s commit=%s built=%s\n", Version, Commit, BuildTime), string(out))
	require.Empty(t, diagnostics, "version metadata must be usable by stdout-only subprocess consumers")
}
