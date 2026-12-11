package mock

import "net/http"

func init() {
	Register(Definition{
		ID:           "siem/apache-doris",
		Auth:         []string{"sql", "MySQL wire protocol (port 9030)"},
		Pagination:   []string{"SQL LIMIT N+1"},
		Capabilities: []string{"device.health"},
		Datasets:     []string{"doris-hosts", "doris-software", "doris-alerts", "doris-vulns", "doris-events"},
	}, func(o Options) http.Handler {
		return http.NotFoundHandler()
	})
}
