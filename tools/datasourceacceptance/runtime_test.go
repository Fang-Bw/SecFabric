package main

import (
	"context"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/catalog"
	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/mockaudit"
	"github.com/JimWen/secfabric/internal/schema"
	"github.com/stretchr/testify/require"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientRestrictsOriginAndNeverLeaksErrorBody(t *testing.T) {
	for _, origin := range []string{"http://127.0.0.1:8080", "http://127.0.0.1:8081", "http://127.0.0.1:8082", "http://127.0.0.1:8083", "https://example.invalid", "http://localhost:49876"} {
		_, err := newClient(origin)
		require.Error(t, err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"code":"SF_AUTH_REQUIRED","message":"fake-secret"}`))
	}))
	defer server.Close()
	client, err := newClient(server.URL)
	require.NoError(t, err)
	err = client.call(context.Background(), "GET", "/api/v1/devices", nil, nil)
	require.ErrorContains(t, err, "SF_AUTH_REQUIRED")
	require.NotContains(t, err.Error(), "fake-secret")
}
func TestClientDoesNotFollowRedirects(t *testing.T) {
	reached := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	defer other.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL, 302) }))
	defer server.Close()
	client, err := newClient(server.URL)
	require.NoError(t, err)
	require.Error(t, client.call(context.Background(), "GET", "/readyz", nil, nil))
	require.False(t, reached)
}
func TestInventoryIncludesEveryEligibleCatalogPackage(t *testing.T) {
	fleet, err := inventory(time.Now())
	require.NoError(t, err)
	entries, err := catalog.Entries()
	require.NoError(t, err)
	want := 0
	for _, e := range entries {
		if eligible(e) {
			want++
		}
	}
	require.Len(t, fleet, want)
	require.Greater(t, want, 100)
	for _, f := range fleet {
		require.NotNil(t, f.Package)
		require.NotEmpty(t, f.Definition.ID)
		require.Len(t, f.Reads, len(f.Package.Datasets)+readonlyCount(f.Package))
	}
}

func TestOutboundGuardNeverDialsUnownedService(t *testing.T) {
	reached := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true; w.WriteHeader(200) }))
	defer target.Close()
	guard := &outbound{hosts: map[string]bool{}}
	req := httptest.NewRequest("GET", target.URL+"/inventory", nil)
	denied := httptest.NewRecorder()
	guard.ServeHTTP(denied, req)
	require.Equal(t, 403, denied.Code)
	require.False(t, reached)
	guard.allow(target.URL)
	allowed := httptest.NewRecorder()
	guard.ServeHTTP(allowed, req)
	require.Equal(t, 200, allowed.Code)
	require.True(t, reached)
}

func TestClientSendsAnObjectForBodylessPost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.NotNil(t, body, "REST parser rejects JSON null")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	client, err := newClient(server.URL)
	require.NoError(t, err)
	require.NoError(t, client.call(context.Background(), "POST", "/api/v1/catalog/fixture/install", nil, nil))
}

func TestClientOmitsOptionalNullsFromInternalRequestTypes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		_, found := body["sort"]
		require.False(t, found, "optional sort must be absent, not null")
		_, found = body["dataTypes"]
		require.False(t, found, "optional dataTypes must be absent, not null")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	client, err := newClient(server.URL)
	require.NoError(t, err)
	require.NoError(t, client.call(context.Background(), "POST", "/api/v1/data/searches", dataquery.Request{Kind: "asset"}, nil))
}

func TestAllReadCredentialsSatisfyDeviceSchema(t *testing.T) {
	fleet, err := inventory(time.Now())
	require.NoError(t, err)
	for _, f := range fleet {
		t.Run(f.Entry.ID, func(t *testing.T) {
			config, secrets, err := mockaudit.ReadCredentials(f.Package, f.Definition, "http://127.0.0.1:49152")
			require.NoError(t, err)
			maps.Copy(config, secrets)
			compiled, err := schema.Compile(f.Package.Connector.Credentials)
			require.NoError(t, err)
			require.True(t, compiled.Validate(config) == nil, "recipe must satisfy the device credential schema")
		})
	}
}

func TestBrowserSelectionsCoverEveryCatalogGroupWithCurrentBusinessInventory(t *testing.T) {
	fleet, err := inventory(time.Now())
	require.NoError(t, err)
	selections, err := browserSelections(fleet)
	require.NoError(t, err)
	groups := []string{}
	for _, selection := range selections {
		groups = append(groups, selection.Group)
		if selection.Group == "operations" {
			request := selection.Request.(dataquery.Request)
			require.Equal(t, "asset", request.Kind)
			require.Equal(t, []string{"business"}, request.DataTypes)
			require.Equal(t, "servicenow-cmdb", selection.Package)
		}
	}
	require.ElementsMatch(t, []string{"cloud", "demo", "intelligence", "open-source", "operations", "security"}, groups)
}
