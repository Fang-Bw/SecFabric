package mockvendor

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/intel/threatbook/fixture"
	"net/http"
)

// New serves independently authored protocol fixtures; callers own its listener.
func New(seed int64, credential string) http.Handler {
	return fixture.New("claudsandbox-v3", seed, credential)
}
