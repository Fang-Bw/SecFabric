package mockvendor

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/ndr/qianxin/protocol"
	"net/http"
)

// New creates an independently authored local native-protocol fixture.
func New(seed int64, credential string) http.Handler { return protocol.New(seed, credential, false) }
