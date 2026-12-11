// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"context"

	"github.com/JimWen/secfabric/internal/admin"
	"github.com/JimWen/secfabric/internal/app/restful/internal/config"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/change"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/dispatch"
	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/health"
	"github.com/JimWen/secfabric/internal/notification"
	"github.com/JimWen/secfabric/internal/query"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Dispatch      *dispatch.Service
	Catalog       *catalog.Service
	DataQuery     *dataquery.Service
	Changes       *change.Service
	Notifications *notification.Service
	Config        config.Config
	DB            *gorm.DB
	Auth          *auth.Service
	Admin         *admin.Service
	Registry      *registry.Service
	Devices       *device.Service
	Query         *query.Service
	Executor      *executor.Executor
	Health        *health.Scheduler
	XDRMetadata   *datakind.XDRProvider
}

func NewServiceContext(c config.Config, db *gorm.DB) (*ServiceContext, error) {
	policy, err := secret.NewEnvPolicy(c.Security.SecretEnvPrefix)
	if err != nil {
		return nil, err
	}
	authentication := auth.New(db, c.Auth(), nil)
	keys, err := secret.Load(c.DataDir, logx.Alert)
	if err != nil {
		return nil, err
	}
	outbound, err := egress.New(egress.Config{ProxyURL: c.Security.EgressProxy, Allowlist: c.Security.EgressAllowlist})
	if err != nil {
		return nil, err
	}
	exec := executor.New(executor.Options{Egress: outbound})
	reg := registry.New(db, authentication, c.Packages.RunTestsOnImport)
	devices := device.New(db, authentication, reg, keys, exec, policy)
	queries := query.New(db, authentication, devices, exec, query.Options{Concurrency: c.Query.Concurrency, MaxRows: c.Query.MaxRows, MaxRowsPerDevice: c.Query.MaxRowsPerDevice})
	changes := change.New(db, authentication, devices, exec, change.Options{Interval: c.Changes.Interval})
	dispatches := dispatch.New(db, authentication, queries, changes, dispatch.Options{})
	changes.SetApplyGuard(dispatches.AuthorizeChange)
	changes.SetLifecycleHook(dispatches.QueueChange)
	changes.SetLifecycleRecoveryHook(dispatches.QueueRecovery)
	notifications := notification.New(db, authentication, keys, nil)
	notifications.SetEgress(outbound)
	dqOpts := c.DataQuery.Options()
	var xdrMeta *datakind.XDRProvider
	if c.XDRMetadata.Enabled {
		xdrMeta, err = datakind.NewXDRProvider(context.Background(), c.XDRMetadataConfig(), logx.Alert)
		if err != nil {
			return nil, err
		}
		datakind.SetActiveProvider(xdrMeta)
		dqOpts.KindsProvider = func(context.Context) ([]datakind.Kind, error) {
			return xdrMeta.Kinds(), nil
		}
	}
	return &ServiceContext{Dispatch: dispatches, Catalog: catalog.New(db, reg), DataQuery: dataquery.New(db, authentication, devices, exec, dqOpts), Changes: changes, Notifications: notifications, Config: c, DB: db, Auth: authentication, Admin: admin.New(authentication), Registry: reg, Devices: devices, Executor: exec, Query: queries, Health: health.New(db, devices, health.Options{Interval: c.Health.Interval, Concurrency: c.Health.Concurrency}), XDRMetadata: xdrMeta}, nil
}
