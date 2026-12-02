package cmd

import (
	"net"
	"strings"

	"github.com/spf13/cobra"
)

func listenerNotice(cmd *cobra.Command, host string) {
	address := net.ParseIP(strings.Trim(host, "[]"))
	if strings.EqualFold(host, "localhost") || address != nil && address.IsLoopback() {
		return
	}
	cmd.Println("NOTICE: non-loopback Host exposes SecFabric to the network. Production requires a reverse proxy, TLS, and Security.CookieSecure: true.")
}
