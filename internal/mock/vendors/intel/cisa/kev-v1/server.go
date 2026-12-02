package mockvendor

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// New serves a deterministic synthetic KEV catalog. It contains no IOC feed.
func New(seed int64, _ string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/sites/default/files/feeds/known_exploited_vulnerabilities.json" {
			http.NotFound(w, r)
			return
		}
		entries := []map[string]any{}
		for i := int64(0); i < 3; i++ {
			entries = append(entries, map[string]any{"cveID": fmt.Sprintf("CVE-2026-%05d", 47000+(seed%1000+1000)%1000+i), "vendorProject": "Example", "product": "Synthetic Gateway", "vulnerabilityName": "Synthetic parser finding", "dateAdded": "2026-04-03", "shortDescription": "Synthetic vulnerability for local protocol checks", "requiredAction": "Apply remediation", "dueDate": "2026-04-24", "knownRansomwareCampaignUse": "Unknown", "notes": ""})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"title": "Synthetic KEV catalog", "catalogVersion": "2026.10.07", "dateReleased": "2026-10-07T00:00:00Z", "count": len(entries), "vulnerabilities": entries})
	})
}
