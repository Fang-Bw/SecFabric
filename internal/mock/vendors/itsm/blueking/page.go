package blueking

import (
	"fmt"
	"maps"
	"net/http"

	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/ticketpage"
)

func (h *handler) servePage(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet || r.URL.Path != "/ticket/detail" {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	row := h.ticketByID(r.URL.Query().Get("id"))
	if row == nil {
		ticketpage.Render(w, nil)
		return true
	}
	fields := map[string]string{}
	for _, f := range row["fields"].([]field) {
		fields[f.Key] = f.Value
	}
	sn := row["sn"].(string)
	ticket := &ticketpage.Ticket{Number: sn, Title: row["title"].(string), Type: row["service_type"].(string), Status: row["current_status"].(string), Priority: fields["priority"], Created: row["create_at"].(string), Updated: row["update_at"].(string), Description: fields["description"], Entries: append([]ticketpage.Entry(nil), h.logs[sn]...)}
	ticketpage.Render(w, ticket)
	return true
}
func (h *handler) ticketByID(id string) map[string]any {
	for _, row := range h.tickets {
		if fmt.Sprint(row["id"]) == id {
			return row
		}
	}
	return nil
}
func ticketResponse(r *http.Request, row map[string]any) map[string]any {
	out := maps.Clone(row)
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	out["ticket_url"] = scheme + "://" + r.Host + "/ticket/detail?id=" + fmt.Sprint(row["id"])
	return out
}
