package cmd

import (
	"errors"
	"net/http"
	"time"

	"github.com/spf13/cobra"
)

func healthcheckCommand() *cobra.Command {
	command := &cobra.Command{Use: "healthcheck", Short: "Check HTTP readiness (usable in shell-free containers)", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		address, err := cmd.Flags().GetString("url")
		if err != nil {
			return err
		}
		request, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, address, nil)
		if err != nil {
			return errors.New("invalid readiness URL")
		}
		client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
		defer client.CloseIdleConnections()
		response, err := client.Do(request)
		if err != nil {
			return errors.New("readiness request failed")
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return errors.New("server is not ready")
		}
		return nil
	}}
	command.Flags().String("url", "http://127.0.0.1:8080/readyz", "Readiness endpoint")
	return command
}
