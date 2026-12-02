package cmd

import (
	"bytes"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestNonLoopbackListenerNotice(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "127.1.2.3", "::1", "[::1]", "localhost"} {
		var output bytes.Buffer
		command := &cobra.Command{}
		command.SetOut(&output)
		listenerNotice(command, host)
		require.Empty(t, output.String())
	}
	for _, host := range []string{"0.0.0.0", "::", "192.0.2.4", "console.example.test", ""} {
		var output bytes.Buffer
		command := &cobra.Command{}
		command.SetOut(&output)
		listenerNotice(command, host)
		require.Equal(t, 1, bytes.Count(output.Bytes(), []byte("NOTICE:")))
		require.Contains(t, output.String(), "reverse proxy, TLS, and Security.CookieSecure: true")
	}
}
