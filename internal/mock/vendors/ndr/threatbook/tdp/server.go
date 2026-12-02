// Package tdp combines the legacy host-query and response protocols.
package tdp

import (
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/vendors/intel/threatbook/fixture"
)

// New gives each device independent response state and an authenticated host API.
func New(seed int64, credential string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/web/host/getFallHostSumList", fixture.New("tdp-host", seed, credential))
	mux.Handle("/api/v1/linkage_block/deny_list/operate", fixture.New("tdp", seed, credential))
	return mux
}
