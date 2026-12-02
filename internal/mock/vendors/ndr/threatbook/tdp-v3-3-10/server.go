package mockvendor

import (
	_ "embed"
	"github.com/JimWen/secfabric/internal/mock/vendors/ndr/threatbook/c1protocol"
	"net/http"
)

//go:embed routes.json
var routes []byte

// New returns an authenticated raw-response simulator, not a device certification.
func New(seed int64, credential string) http.Handler {
	return c1protocol.New(routes, "sha256", seed, credential)
}
