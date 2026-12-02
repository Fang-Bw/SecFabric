package mockvendor

import (
	base "github.com/JimWen/secfabric/internal/mock/vendors/firewall/qianxin/secgate3600-address"
	"net/http"
)

func New(_ int64, credential string) http.Handler { return base.Family("http-x", credential) }
