// Package mockvendor is an independently authored vendor protocol simulator.
package mockvendor

import (
	_ "embed"
	"github.com/JimWen/secfabric/internal/mock/vendors/gateway/b5protocol"
	"net/http"
)

//go:embed profile.json
var profile []byte

// New creates a simulator without opening sockets.
func New(seed int64, credential string) http.Handler {
	return b5protocol.New(profile, seed, credential)
}
