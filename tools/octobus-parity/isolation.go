package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// The OS policy is inherited by reference runtimes, including service children.
// It is deliberately not a fixture setting: a wrong vendor endpoint must fail
// before any outbound packet can reach that vendor.
const referenceNetworkPolicyBase = `(version 1)
(allow default)
(deny network-outbound (remote ip "*:*"))
(allow network-outbound (remote ip "localhost:*"))
(deny network-outbound (remote ip "localhost:8080"))
(deny network-outbound (remote ip "localhost:8081"))
(deny network-outbound (remote ip "localhost:8082"))
(deny network-outbound (remote ip "localhost:8083"))
`

// Keep the blanket deny IP-filtered: an unfiltered network-outbound deny makes
// localhost port exclusions ineffective on macOS. Separate explicit denies
// also cover the machine's interface addresses matched by "localhost".
// Extra ports only tighten the immutable base policy; no fixture/environment
// setting can replace it. Numeric ports cannot inject sandbox expressions.
func referenceNetworkPolicy(additionalDeniedPorts ...uint16) string {
	var policy strings.Builder
	policy.WriteString(referenceNetworkPolicyBase)
	for _, port := range additionalDeniedPorts {
		fmt.Fprintf(&policy, "(deny network-outbound (remote ip \"localhost:%d\"))\n", port)
	}
	return policy.String()
}

func isolatedReferenceCommand(ctx context.Context, binary string, args ...string) (*exec.Cmd, error) {
	if runtime.GOOS != "darwin" {
		return nil, fmt.Errorf("reference network isolation is unavailable on %s; refusing to run", runtime.GOOS)
	}
	// Use the OS executable, never a PATH replacement. Launch failure is fatal;
	// there is no unconfined fallback or case/environment opt-out.
	argv := append([]string{"-p", referenceNetworkPolicy(), binary}, args...)
	return exec.CommandContext(ctx, "/usr/bin/sandbox-exec", argv...), nil
}

func referenceRuntimeEnvironment(token string) []string {
	result := []string{}
	for _, entry := range os.Environ() {
		key := strings.ToLower(strings.SplitN(entry, "=", 2)[0])
		switch key {
		case "npm_config_offline", "npm_config_legacy_peer_deps", "npm_config_install_links", "goproxy", "http_proxy", "https_proxy", "all_proxy":
			continue
		}
		result = append(result, entry)
	}
	return append(result, "npm_config_offline=true", "npm_config_legacy_peer_deps=true", "npm_config_install_links=true", "GOPROXY=off", token)
}
