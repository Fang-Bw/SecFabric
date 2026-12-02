package mockvendor

import (
	cfw "github.com/JimWen/secfabric/internal/mock/vendors/firewall/tencent/cfw"
	"net/http"
)

func New(_ int64, credential string) http.Handler { return cfw.Family("lighthouse", credential) }
