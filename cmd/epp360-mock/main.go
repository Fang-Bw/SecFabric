package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JimWen/secfabric/internal/eppmock"
)

func envOrDefault(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func main() {
	var (
		listen    = flag.String("listen", envOrDefault("EPP_MOCK_LISTEN", "127.0.0.1:18081"), "HTTP listen address (host:port)")
		appName   = flag.String("app-name", envOrDefault("EPP_MOCK_APP_NAME", "secfabric-epp-app"), "360 EPP OpenAPI application name")
		appKey    = flag.String("app-key", envOrDefault("EPP_MOCK_APP_KEY", "fake-epp-app-key"), "360 EPP OpenAPI app_key")
		appSecret = flag.String("app-secret", envOrDefault("EPP_MOCK_APP_SECRET", "fake-epp-secret-key-for-mock-only-1234567890"), "360 EPP OpenAPI app_secret")
		iv        = flag.String("iv", envOrDefault("EPP_MOCK_IV", "a1q86422V5x9m2k1"), "360 EPP OpenAPI AES-256-CBC IV")
		tokenTTL  = flag.Duration("token-ttl", 30*time.Minute, "Issued accessToken TTL")
	)
	flag.Parse()

	mockSrv := eppmock.New(eppmock.Config{
		AppName:   *appName,
		AppKey:    *appKey,
		AppSecret: *appSecret,
		IV:        *iv,
		TokenTTL:  *tokenTTL,
	})

	httpSrv := &http.Server{
		Addr:              *listen,
		Handler:           mockSrv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("360 EPP OpenAPI Mock listening on http://%s (app_name=%s)\n", *listen, mockSrv.Config().AppName)
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("epp360-mock failed: %v", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}
}
