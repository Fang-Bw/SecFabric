package registry_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/registry"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/stretchr/testify/require"
)

func TestHistoricalBinaryDatabaseUpgrade(t *testing.T) {
	for _, baseline := range []string{"r3", "r11b", "r13c"} {
		t.Run(baseline, func(t *testing.T) { exerciseHistoricalDatabase(t, baseline) })
	}
}

func exerciseHistoricalDatabase(t *testing.T, baseline string) {
	original, err := os.ReadFile(filepath.Join("testdata/upgrade", baseline, "metadata.db"))
	require.NoError(t, err)
	database := filepath.Join(t.TempDir(), "metadata.db")
	require.NoError(t, os.WriteFile(database, original, 0600))
	db, err := dal.Open(dal.Config{DSN: database})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	authentication := auth.New(db, auth.Config{}, nil)
	login, err := authentication.Login(context.Background(), "admin", "fake-upgrade-changed-password")
	require.NoError(t, err)
	actor, err := authentication.AuthenticateSession(context.Background(), login.SessionToken)
	require.NoError(t, err)
	ctx := rbac.WithPrincipal(context.Background(), actor)
	reg := registry.New(db, authentication, true)
	keys, err := secret.New([]byte("fake-upgrade-master-key-32-bytes"))
	require.NoError(t, err)
	exec := executor.New(executor.Options{})
	t.Cleanup(exec.Close)
	devices := device.New(db, authentication, reg, keys, exec)
	cat := catalog.New(db, reg)
	var packages []model.PackageRecord
	require.NoError(t, db.Order("id").Find(&packages).Error)
	require.NotEmpty(t, packages)
	for _, row := range packages {
		require.Zero(t, row.StorageVersion, "migration identifies historical format without rewriting it")
		p, err := registry.Decode(row)
		require.NoError(t, err, row.Name)
		require.Equal(t, row.Digest, p.Digest)
	}
	var fleet []model.Device
	require.NoError(t, db.Order("id").Find(&fleet).Error)
	require.NotEmpty(t, fleet)
	for _, row := range fleet {
		handler, err := mock.New("demo/"+row.PackageName, mock.Options{Seed: 42, Credential: "fake-upgrade-device-password"})
		require.NoError(t, err)
		upstream := httptest.NewServer(handler)
		t.Cleanup(upstream.Close)
		var config map[string]any
		require.NoError(t, json.Unmarshal([]byte(row.Config), &config))
		config["base_url"] = upstream.URL
		_, err = devices.Update(ctx, row.ID, device.WriteInput{Config: config})
		require.NoError(t, err)
		probe, err := devices.Probe(ctx, device.ProbeInput{DeviceID: row.ID})
		require.NoError(t, err)
		require.True(t, probe.Success, "%s: %v", row.PackageName, probe.Error)
		installed, err := cat.Install(ctx, row.PackageName)
		require.NoError(t, err, row.PackageName)
		switched, err := devices.Switch(ctx, row.ID, device.SwitchInput{PackageName: row.PackageName, PackageVersion: installed.Package.Version})
		require.NoError(t, err)
		require.Equal(t, installed.Package.Version, switched.Device.PackageVersion)
		probe, err = devices.Probe(ctx, device.ProbeInput{DeviceID: row.ID})
		require.NoError(t, err)
		require.True(t, probe.Success, "%s: %v", row.PackageName, probe.Error)
	}
	for _, old := range packages {
		var after model.PackageRecord
		require.NoError(t, db.First(&after, old.ID).Error)
		require.Equal(t, old.Spec, after.Spec)
		require.Equal(t, old.Digest, after.Digest)
		require.Zero(t, after.StorageVersion)
	}
	unchanged, err := os.ReadFile(filepath.Join("testdata/upgrade", baseline, "metadata.db"))
	require.NoError(t, err)
	require.Equal(t, original, unchanged, "fixture database is read-only")
}
