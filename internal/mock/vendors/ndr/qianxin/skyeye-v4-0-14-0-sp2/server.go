// Package skyeye provides independent fixtures for SkyEye v4 request contracts.
package skyeye

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// New simulates D33 cross-version field facts, not a verified v4 device response.
func New(seed int64, credential string) http.Handler {
	rows := syntheticAlerts(seed, time.Now().UTC())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("csrf_token") != credential || r.Header.Get("Cookie") != "session="+credential {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"status":403}`))
			return
		}
		if r.Method != "GET" || !supported(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		nonce, err := strconv.Atoi(r.URL.Query().Get("r"))
		if err != nil || nonce < 100000 || nonce > 999999 {
			http.Error(w, "invalid nonce", http.StatusBadRequest)
			return
		}
		data := map[string]any{"status": 1000, "fixture": "unmapped"}
		if r.URL.Path == "/skyeye/v1/alarm/alarm/list" {
			data, err = alarmPage(r, rows)
		}
		if err != nil {
			http.Error(w, "invalid paging or time range", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": 200, "data": data})
	})
}

func supported(path string) bool {
	switch path {
	case "/skyeye/v1/alarm/alarm/list", "/skyeye/v1/alarm/alarm/alarm-params", "/skyeye/v1/monitor-center/dashboard/view":
		return true
	default:
		return false
	}
}

func syntheticAlerts(seed int64, now time.Time) []map[string]any {
	rows := make([]map[string]any, 21)
	for i := range rows {
		rows[i] = map[string]any{
			"threat_name": fmt.Sprintf("Synthetic C2 detection %d-%d", seed, i+1),
			"alarm_sip":   "192.0.2.84", "attack_sip": "198.51.100.84", "hazard_level": "高危",
			"latest_time": now.Truncate(time.Minute).Add(-time.Duration(i+1) * time.Minute).UnixMilli(),
		}
	}
	return rows
}

func alarmPage(r *http.Request, rows []map[string]any) (map[string]any, error) {
	q := r.URL.Query()
	page, e1 := strconv.Atoi(q.Get("offset"))
	limit, e2 := strconv.Atoi(q.Get("limit"))
	start, e3 := strconv.ParseInt(q.Get("start_time"), 10, 64)
	end, e4 := strconv.ParseInt(q.Get("end_time"), 10, 64)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || page < 1 || limit < 1 || start > end {
		return nil, fmt.Errorf("invalid alarm query")
	}
	matched := []map[string]any{}
	for _, row := range rows {
		timestamp := row["latest_time"].(int64)
		if timestamp >= start && timestamp <= end {
			matched = append(matched, row)
		}
	}
	items := []map[string]any{}
	// Bound the page before multiplying to avoid integer overflow on arbitrary input.
	if page-1 <= len(matched)/limit {
		offset := (page - 1) * limit
		items = matched[offset : offset+min(limit, len(matched)-offset)]
	}
	return map[string]any{"status": 1000, "items": items, "total": len(matched)}, nil
}
