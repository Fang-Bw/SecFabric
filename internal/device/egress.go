package device

import (
	"context"

	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func (s *Service) validateEgress(ctx context.Context, pkg *pkgspec.Package, config, secrets map[string]any) error {
	if err := s.executor.ValidateEgress(ctx, executor.Device{PackageRef: pkg, Config: config, Secret: secrets}); err != nil {
		return metastore.Error(403, "SF_EGRESS_DENIED", "Device baseURL is outside the global egress allowlist or cannot be validated")
	}
	return nil
}
