package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A blanket outbound deny plus a localhost allow can silently defeat port
// exclusions on macOS. Exercise the OS boundary with owned listeners, never
// by attempting to connect to any of the permanently protected user ports.
func TestReferenceIsolationRejectsAdditionalLocalPort(t *testing.T) {
	if runtime.GOOS != "darwin" {
		_, err := isolatedReferenceCommand(context.Background(), "unused")
		require.ErrorContains(t, err, "network isolation is unavailable")
		return
	}
	denied := isolationPortListener(t, "0.0.0.0:0")
	allowed := isolationPortListener(t, "127.0.0.1:0")
	port := denied.Addr().(*net.TCPAddr).Port
	targets := map[string]string{
		"loopback":  net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
		"localhost": net.JoinHostPort("localhost", strconv.Itoa(port)),
		"interface": net.JoinHostPort(isolationLocalIPv4(t), strconv.Itoa(port)),
	}
	for _, address := range targets {
		connection, err := net.DialTimeout("tcp4", address, time.Second)
		require.NoError(t, err, "control: the owned listener must be reachable without the sandbox")
		require.NoError(t, connection.Close())
	}
	binary, err := os.Executable()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	command, err := isolatedReferenceCommand(ctx, binary, "-test.run", "^TestReferencePortIsolationHelper$")
	require.NoError(t, err)
	// Tighten the normal launcher's policy with P; production launches retain
	// the same fixed protected set and have no case/environment override.
	command.Args[2] = referenceNetworkPolicy(uint16(port))
	work := t.TempDir()
	raw, err := json.Marshal(targets)
	require.NoError(t, err)
	command.Env = append(os.Environ(), "PARITY_PORT_MODE=parent", "PARITY_PORT_WORK="+work,
		"PARITY_PORT_ALLOWED="+allowed.Addr().String(), "PARITY_PORT_DENIED="+string(raw))
	output, err := command.CombinedOutput()
	require.NoError(t, err, "%s", output)
	for _, mode := range []string{"parent", "descendant"} {
		raw, err := os.ReadFile(filepath.Join(work, mode+".json"))
		require.NoError(t, err)
		var result map[string]string
		require.NoError(t, json.Unmarshal(raw, &result))
		require.Equal(t, "allowed", result["allowed"], "%s: unexcluded port Q must remain reachable", mode)
		for name := range targets {
			t.Run(mode+"/"+name, func(t *testing.T) {
				require.Equal(t, "denied", result[name], "excluded port P must fail with EPERM/EACCES")
			})
		}
	}
}

func TestReferenceNetworkPolicyAlwaysProtectsUserPorts(t *testing.T) {
	// These ports must never be probed. Check the constructed policy contract;
	// the real enforcement of this rule shape is tested on owned port P above.
	for _, extra := range [][]uint16{nil, {0}, {49152, 8080, 65535}} {
		policy := referenceNetworkPolicy(extra...)
		for _, port := range []int{8080, 8081, 8082, 8083} {
			require.Contains(t, policy, fmt.Sprintf("(deny network-outbound (remote ip \"localhost:%d\"))", port))
		}
	}
}

func isolationPortListener(t *testing.T, address string) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp4", address)
	require.NoError(t, err)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			_ = connection.Close()
		}
	}()
	t.Cleanup(func() { _ = listener.Close(); <-done })
	port := listener.Addr().(*net.TCPAddr).Port
	require.False(t, port >= 8080 && port <= 8083, "never probe a protected user port")
	return listener
}

func isolationLocalIPv4(t *testing.T) string {
	t.Helper()
	addresses, err := net.InterfaceAddrs()
	require.NoError(t, err)
	for _, address := range addresses {
		ip, _, err := net.ParseCIDR(address.String())
		if err == nil && ip.To4() != nil && ip.IsGlobalUnicast() && !ip.IsLoopback() {
			return ip.String()
		}
	}
	t.Fatal("port isolation regression requires a local non-loopback IPv4 interface")
	return ""
}

func TestReferencePortIsolationHelper(t *testing.T) {
	mode := os.Getenv("PARITY_PORT_MODE")
	if mode == "" {
		return
	}
	var targets map[string]string
	require.NoError(t, json.Unmarshal([]byte(os.Getenv("PARITY_PORT_DENIED")), &targets))
	targets["allowed"] = os.Getenv("PARITY_PORT_ALLOWED")
	result := make(map[string]string)
	for name, address := range targets {
		_, port, err := net.SplitHostPort(address)
		require.NoError(t, err)
		number, err := strconv.Atoi(port)
		require.NoError(t, err)
		require.False(t, number >= 8080 && number <= 8083, "never probe a protected user port")
		connection, err := net.DialTimeout("tcp4", address, time.Second)
		switch {
		case err == nil:
			result[name] = "allowed"
			_ = connection.Close()
		case errors.Is(err, syscall.EPERM), errors.Is(err, syscall.EACCES):
			result[name] = "denied"
		default:
			result[name] = err.Error()
		}
	}
	raw, err := json.Marshal(result)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(os.Getenv("PARITY_PORT_WORK"), mode+".json"), raw, 0600))
	if mode != "parent" {
		return
	}
	binary, err := os.Executable()
	require.NoError(t, err)
	child := exec.Command(binary, "-test.run", "^TestReferencePortIsolationHelper$")
	child.Env = append(os.Environ(), "PARITY_PORT_MODE=descendant")
	output, err := child.CombinedOutput()
	require.NoError(t, err, "%s", output)
}
