// Package topsec provides an independent synthetic native endpoint.
package topsec

import (
	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/topsec/protocol"
	"net/http"
)

func New(_ int64, credential string) http.Handler { return protocol.New("262406", credential) }
