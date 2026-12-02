package servicenow

import (
	"net/http"
	"strings"

	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/ticketpage"
)

func (s *server) servePage(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		return false
	}
	switch r.URL.Path {
	case "/incident.do", "/change_request.do", "/problem.do":
	default:
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	table := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), ".do")
	row := s.records[table][r.URL.Query().Get("sys_id")]
	if row == nil {
		ticketpage.Render(w, nil)
		return true
	}
	ticket := &ticketpage.Ticket{Number: row["number"], Title: row["short_description"], Type: table, Status: row["state"], Priority: row["priority"], Group: referenceLabel("sys_user_group", row["assignment_group"]), Assignee: referenceLabel("sys_user", row["assigned_to"]), Created: row["sys_created_on"], Updated: row["sys_updated_on"], Description: row["description"]}
	for i, entry := range s.journals {
		if entry["element_id"] == row["sys_id"] && entry["name"] == table {
			ticket.Entries = append(ticket.Entries, ticketpage.Entry{At: entry["sys_created_on"], Kind: entry["element"], Body: entry["value"], Sequence: i})
		}
	}
	ticketpage.Render(w, ticket)
	return true
}
func referenceLabel(table, id string) string {
	for name, value := range referenceNames[table] {
		if value == id {
			return name + " (" + id + ")"
		}
	}
	return id
}
