package mockvendor

import "net/http"

func New(_ int64, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != credential {
			w.WriteHeader(401)
			return
		}
		if r.Method != "GET" || r.URL.Path != "/ips/eventList/detail/false/dns/false" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><body><table id="mytable"><tr><td colspan="5">No events</td></tr></table></body></html>`))
	})
}
