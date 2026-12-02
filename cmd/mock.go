package cmd

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/spf13/cobra"
)

func mockCommand() *cobra.Command {
	listen := "127.0.0.1:0"
	seed := int64(42)
	fault := "none"
	command := &cobra.Command{Use: "mock <mock-id>", Short: "Run an isolated deterministic data source", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		host, _, err := net.SplitHostPort(listen)
		if err != nil || host != "127.0.0.1" {
			return fmt.Errorf("mock must listen on 127.0.0.1")
		}
		credential, err := auth.RandomSecret()
		if err != nil {
			return err
		}
		handler, err := mock.New(args[0], mock.Options{Seed: seed, Credential: credential, Fault: fault})
		if err != nil {
			return err
		}
		listener, err := net.Listen("tcp", listen)
		if err != nil {
			return err
		}
		server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
		ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- server.Serve(listener) }()
		cmd.Printf("Mock %s: http://%s\nUsername: demo\nCredential (shown once): %s\n", args[0], listener.Addr(), credential)
		select {
		case err := <-done:
			if err != http.ErrServerClosed {
				return err
			}
		case <-ctx.Done():
			shutdown, stop := context.WithTimeout(context.Background(), 3*time.Second)
			defer stop()
			_ = server.Shutdown(shutdown)
			_ = server.Close()
			<-done
		}
		return nil
	}}
	command.Flags().StringVar(&listen, "listen", listen, "Loopback address and port")
	command.Flags().Int64Var(&seed, "seed", seed, "Deterministic virtual-world seed")
	command.Flags().StringVar(&fault, "fault", fault, "Fault mode: none, error, rate-limit, delay, disconnect")
	return command
}
