package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The allowed destination belongs to this test; the denied destination is an
// RFC 5737 documentation address, never a vendor or protected user port.
func TestReferenceProcessesCannotLeaveLoopback(t *testing.T) {
	if runtime.GOOS != "darwin" {
		_, err := startGateway(context.Background(), "unused", t.TempDir(), nil)
		require.ErrorContains(t, err, "network isolation is unavailable")
		return
	}
	loop, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer loop.Close()
	work := t.TempDir()
	binary, err := os.Executable()
	require.NoError(t, err)
	wrapper := filepath.Join(work, "reference-fixture")
	require.NoError(t, os.WriteFile(wrapper, []byte("#!/bin/sh\nexec \"$PARITY_HELPER_BINARY\" -test.run '^TestReferenceIsolationHelper$' -- \"$@\"\n"), 0700))
	t.Setenv("PARITY_HELPER_BINARY", binary)
	t.Setenv("PARITY_HELPER_WORK", work)
	t.Setenv("PARITY_HELPER_LOOP", loop.Addr().String())
	t.Setenv("PARITY_HELPER_EXTERNAL", "192.0.2.1:9")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	gateway, err := startGateway(ctx, wrapper, work, nil)
	if err != nil {
		log, _ := os.ReadFile(filepath.Join(work, "gateway.log"))
		t.Log(string(log))
	}
	require.NoError(t, err)
	defer gateway.close()
	require.NoError(t, gateway.cli(ctx, "probe"))
	for _, name := range []string{"gateway", "descendant", "cli"} {
		raw, err := os.ReadFile(filepath.Join(work, name+".json"))
		require.NoError(t, err)
		var result map[string]bool
		require.NoError(t, json.Unmarshal(raw, &result))
		require.True(t, result["loopback"], name)
		require.True(t, result["denied"], "%s must get EPERM connecting to the documentation address", name)
		require.True(t, result["offline"], "%s must install runtime dependencies from the prepared cache", name)
	}
}

func TestReferenceIsolationHelper(t *testing.T) {
	work := os.Getenv("PARITY_HELPER_WORK")
	if work == "" {
		return
	}
	mode := "cli"
	args := strings.Join(os.Args, " ")
	if strings.Contains(args, "probe-child") {
		mode = "descendant"
	}
	if strings.Contains(args, " serve ") {
		mode = "gateway"
	}
	loop, err := net.DialTimeout("tcp", os.Getenv("PARITY_HELPER_LOOP"), time.Second)
	allowed := err == nil
	if loop != nil {
		_ = loop.Close()
	}
	outside, err := net.DialTimeout("tcp", os.Getenv("PARITY_HELPER_EXTERNAL"), time.Second)
	denied := errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES)
	if outside != nil {
		_ = outside.Close()
	}
	raw, err := json.Marshal(map[string]bool{"loopback": allowed, "denied": denied, "offline": os.Getenv("npm_config_offline") == "true"})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(work, mode+".json"), raw, 0600))
	if mode != "gateway" {
		return
	}
	child := exec.Command(os.Getenv("PARITY_HELPER_BINARY"), "-test.run", "^TestReferenceIsolationHelper$", "--", "probe-child")
	require.NoError(t, child.Run())
	var address string
	for i, arg := range os.Args {
		if arg == "--addr" && i+1 < len(os.Args) {
			address = os.Args[i+1]
		}
	}
	listener, err := net.Listen("tcp", address)
	require.NoError(t, err)
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		_ = conn.Close()
	}
}
