// Package mockvendor selects the separate Qiming wire shape.
package mockvendor

import (
	leadsec "github.com/JimWen/secfabric/internal/mock/vendors/waf/leadsec/waf"
	"net/http"
)

// New starts without preloaded rules or address objects.
func New(_ int64, credential string) http.Handler { return leadsec.Family("qiming", credential) }
