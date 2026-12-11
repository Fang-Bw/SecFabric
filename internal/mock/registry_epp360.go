package mock

import (
	"net/http"

	"github.com/JimWen/secfabric/internal/eppmock"
)

func init() {
	Register(Definition{
		ID:           "edr/qihoo-epp-openapi",
		Demo:         b3DetectDemo(true, map[string]any{"app_name": "secfabric-epp-app"}, "app_key", "app_secret", "iv"),
		Auth:         []string{"session", "MD5 query signature", "AES-256-CBC encrypted response envelope"},
		Pagination:   []string{"body page"},
		Capabilities: []string{"device.health", "device.status.read"},
		Datasets:     []string{"epp-hosts", "epp-software", "epp-hardware", "epp-patches", "epp-violations", "epp-security-checks", "epp-groups"},
	}, func(o Options) http.Handler {
		return eppmock.New(eppmock.Config{
			AppName:   "secfabric-epp-app",
			AppKey:    o.Credential,
			AppSecret: o.Credential,
			IV:        o.Credential,
		})
	})
}
