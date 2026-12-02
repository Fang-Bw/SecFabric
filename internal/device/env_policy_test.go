package device_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/JimWen/secfabric/internal/secret"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func deniedReference(t *testing.T, err error, name string) {
	t.Helper()
	var safe *auth.Error
	if !assert.ErrorAs(t, err, &safe) {
		return
	}
	assert.Equal(t, 400, safe.Status)
	assert.Equal(t, "SF_SECRET_REF_DENIED", safe.Code)
	assert.NotContains(t, safe.Message, name)
	assert.NotContains(t, safe.Message, "fake-platform-secret")
}

func TestSecretReferencesDeniedBeforeDeviceWritesAndAdHocHTTP(t *testing.T) {
	f := setup(t)
	token, err := f.Auth.CreateToken(f.Context, auth.CreateTokenInput{Name: "restricted-device-writer", Scopes: []string{rbac.DeviceWrite, rbac.QueryExecute}})
	require.NoError(t, err)
	principal, err := f.Auth.AuthenticateToken(f.Context, token.Secret)
	require.NoError(t, err)
	f.Context = rbac.WithPrincipal(f.Context, principal)
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1); w.WriteHeader(503) }))
	t.Cleanup(server.Close)
	saved, err := f.devices.Create(f.Context, f.input("safe"))
	require.NoError(t, err)
	for _, name := range []string{"SF_MASTER_KEY", "SF_MASTER_KEY_FILE", "SF_META_DSN", "SF_BOOTSTRAP_ADMIN_PASSWORD", "HOME", "AWS_SECRET_ACCESS_KEY"} {
		t.Run(name, func(t *testing.T) {
			if name != "HOME" {
				t.Setenv(name, "fake-platform-secret")
			}
			input := f.input("denied-" + name)
			input.Config["base_url"] = server.URL
			input.Secrets["password"] = "env:" + name
			t.Run("create", func(t *testing.T) { _, err := f.devices.Create(f.Context, input); deniedReference(t, err, name) })
			t.Run("update", func(t *testing.T) {
				_, err := f.devices.Update(f.Context, saved.ID, device.WriteInput{Secrets: input.Secrets})
				deniedReference(t, err, name)
			})
			t.Run("adHoc", func(t *testing.T) {
				_, err := f.devices.Probe(f.Context, device.ProbeInput{PackageName: input.PackageName, PackageVersion: input.PackageVersion, Config: input.Config, Secrets: input.Secrets})
				deniedReference(t, err, name)
			})
		})
	}
	assert.Zero(t, requests.Load(), "denied references must never reach an HTTP transport")
	var count int64
	require.NoError(t, f.DB.Model(&model.Device{}).Count(&count).Error)
	assert.EqualValues(t, 1, count)
}

func TestStoredForbiddenReferenceCannotReachDeviceHTTP(t *testing.T) {
	f := setup(t)
	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1); w.WriteHeader(503) }))
	t.Cleanup(server.Close)
	input := f.input("historical")
	input.Config["base_url"] = server.URL
	saved, err := f.devices.Create(f.Context, input)
	require.NoError(t, err)
	key, err := secret.New(bytes.Repeat([]byte{7}, 32))
	require.NoError(t, err)
	for _, name := range []string{"SF_MASTER_KEY", "SF_META_DSN", "HOME", "AWS_SECRET_ACCESS_KEY"} {
		t.Run(name, func(t *testing.T) {
			if name != "HOME" {
				t.Setenv(name, "fake-platform-secret")
			}
			plain, err := json.Marshal(map[string]any{"password": "env:" + name})
			require.NoError(t, err)
			sealed, err := key.Seal(plain, "device:"+strconv.FormatInt(saved.ID, 10))
			require.NoError(t, err)
			require.NoError(t, f.DB.Model(&model.Device{}).Where("id = ?", saved.ID).Update("secret_cipher", sealed).Error)
			_, err = f.devices.Invoke(f.Context, saved.ID, "system.info", nil)
			deniedReference(t, err, name)
			probe, err := f.devices.Probe(f.Context, device.ProbeInput{DeviceID: saved.ID})
			require.NoError(t, err)
			require.NotNil(t, probe.Error)
			assert.Equal(t, "SF_SECRET_REF_DENIED", probe.Error.Code)
			assert.Zero(t, requests.Load())
		})
	}
}
