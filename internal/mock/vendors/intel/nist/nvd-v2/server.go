package mockvendor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var cveID = regexp.MustCompile(`^CVE-[0-9]{4}-[0-9]{4,}$`)

// New implements the observed CVE and offset-page query shape with synthetic data.
func New(seed int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/rest/json/cves/2.0" {
			http.NotFound(w, r)
			return
		}
		if key := r.Header.Get("apiKey"); key != "" && key != credential {
			http.Error(w, "invalid key", 403)
			return
		}
		rows, err := records(r, seed)
		if err != nil {
			http.Error(w, "invalid query", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rows)
	})
}
func records(r *http.Request, seed int64) (map[string]any, error) {
	q := r.URL.Query()
	id := strings.ToUpper(q.Get("cveId"))
	skip, limit := 0, 20
	if q.Has("startIndex") {
		value, err := strconv.Atoi(q.Get("startIndex"))
		if err != nil || value < 0 {
			return nil, fmt.Errorf("offset")
		}
		skip = value
	}
	if q.Has("resultsPerPage") {
		value, err := strconv.Atoi(q.Get("resultsPerPage"))
		if err != nil || value < 1 || value > 50 {
			return nil, fmt.Errorf("limit")
		}
		limit = value
	}
	ids := []string{}
	if id != "" {
		if !cveID.MatchString(id) {
			return nil, fmt.Errorf("CVE")
		}
		ids = []string{id}
	} else {
		for i := int64(0); i < 3; i++ {
			ids = append(ids, fmt.Sprintf("CVE-2026-%05d", 47000+(seed%1000+1000)%1000+i))
		}
	}
	rows := []any{}
	for _, id := range ids {
		rows = append(rows, map[string]any{"cve": map[string]any{"id": id, "published": "2026-03-01T10:00:00.000", "lastModified": "2026-04-01T10:00:00.000", "descriptions": []any{map[string]any{"lang": "en", "value": "Synthetic parser issue"}}, "metrics": map[string]any{"cvssMetricV31": []any{map[string]any{"cvssData": map[string]any{"baseScore": 8.1, "baseSeverity": "HIGH"}}}}, "weaknesses": []any{}, "references": []any{}, "configurations": []any{}}})
	}
	if keyword := strings.ToLower(q.Get("keywordSearch")); keyword != "" && !strings.Contains("synthetic parser issue", keyword) {
		rows = []any{}
	}
	if severity := q.Get("cvssV3Severity"); severity != "" && severity != "HIGH" {
		rows = []any{}
	}
	inside, err := publicationWindow(q.Get("pubStartDate"), q.Get("pubEndDate"))
	if err != nil {
		return nil, err
	}
	if !inside {
		rows = []any{}
	}
	total := len(rows)
	start := min(skip, total)
	end := min(start+limit, total)
	return map[string]any{"resultsPerPage": end - start, "startIndex": skip, "totalResults": total, "vulnerabilities": rows[start:end]}, nil
}

func publicationWindow(start, end string) (bool, error) {
	published := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	lower, err := optionalTime(start)
	if err != nil {
		return false, err
	}
	upper, err := optionalTime(end)
	if err != nil {
		return false, err
	}
	return (lower.IsZero() || !published.Before(lower)) && (upper.IsZero() || !published.After(upper)), nil
}
func optionalTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Parse(time.RFC3339Nano, value+"Z")
	}
	return parsed, nil
}
