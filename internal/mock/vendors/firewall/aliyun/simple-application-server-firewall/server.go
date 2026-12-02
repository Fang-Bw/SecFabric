// Package mockvendor models native Aliyun protocol fixtures.
package mockvendor

import (
	_ "embed"
	"encoding/json"
	"github.com/JimWen/secfabric/internal/mock/vendors/firewall/aliyun/protocol"
	"net/http"
)

//go:embed responses.json
var responses []byte

func New(_ int64, credential string) http.Handler {
	var actions map[string]protocol.Action
	if err := json.Unmarshal(responses, &actions); err != nil {
		panic(err)
	}
	return protocol.New(credential, "2020-06-01", false, actions)
}
