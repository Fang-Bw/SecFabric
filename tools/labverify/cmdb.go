package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"

	"github.com/JimWen/secfabric/internal/pkglive"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type partialResult struct {
	Package               string             `json:"package"`
	ProductVersion        string             `json:"productVersion"`
	Layer                 string             `json:"layer"`
	GatewayAuthentication string             `json:"gatewayAuthentication"`
	Evidence              pkgspec.LiveReport `json:"evidence"`
}

var cmdbReadPath = regexp.MustCompile(`^/api/v3/(biz/search/[A-Za-z0-9_-]+|hosts/app/[0-9]+/list_hosts|host/topo/relation/read)$`)

// This adapter exists only in the laboratory tool. It never changes package
// authentication or emits a promotable live report. Only the three reviewed
// readonly API paths can reach the explicitly allowed upstream origin.
func cmdbGateway(guard *outbound, origin, user, supplier string) (http.Handler, error) {
	base, err := url.Parse(origin)
	if err != nil || !guard.allowed(origin) || base.Path != "" || base.RawQuery != "" || user == "" || supplier == "" {
		return nil, errors.New("invalid CMDB gateway configuration")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || !cmdbReadPath.MatchString(r.URL.Path) {
			http.Error(w, "CMDB readonly route denied", 403)
			return
		}
		req := r.Clone(r.Context())
		u := *r.URL
		u.Scheme = base.Scheme
		u.Host = base.Host
		u.User = nil
		req.URL = &u
		req.Host = base.Host
		req.Header = make(http.Header)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("BK_User", user)
		req.Header.Set("HTTP_BLUEKING_SUPPLIER_ID", supplier)
		response := httptest.NewRecorder()
		guard.ServeHTTP(response, req)
		if response.Code >= 300 && response.Code < 400 {
			http.Error(w, "upstream redirect denied", 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(response.Code)
		_, _ = w.Write(response.Body.Bytes())
	}), nil
}
func runCMDB(ctx context.Context, guard *outbound, raw string) (partialResult, error) {
	parts := strings.SplitN(raw, ",", 2)
	if len(parts) != 2 || !versionPattern.MatchString(parts[0]) {
		return partialResult{}, errors.New("CMDB target must be product-version,private-env-file")
	}
	p, validation := pkgspec.Load("packages/cmdb/blueking-cmdb-v3")
	if len(validation.Errors) > 0 {
		return partialResult{}, errors.New("invalid CMDB package")
	}
	d, err := pkglive.ReadEnvironment(parts[1])
	if err != nil {
		return partialResult{}, err
	}
	d, err = pkglive.PrepareDevice(p, d)
	if err != nil {
		return partialResult{}, err
	}
	origin, _ := d.Config["base_url"].(string)
	user, _ := d.Config["bk_username"].(string)
	supplier, _ := d.Config["bk_supplier_account"].(string)
	handler, err := cmdbGateway(guard, origin, user, supplier)
	if err != nil {
		return partialResult{}, err
	}
	l, err := listener()
	if err != nil {
		return partialResult{}, err
	}
	server := httptest.NewUnstartedServer(handler)
	server.Listener.Close()
	server.Listener = l
	server.Start()
	defer server.Close()
	d.Config["base_url"] = server.URL
	evidence, err := pkglive.Run(ctx, p, d, parts[0])
	return partialResult{Package: "blueking-cmdb-v3", ProductVersion: parts[0], Layer: "cmdb_api", GatewayAuthentication: "not_verified", Evidence: evidence}, err
}
