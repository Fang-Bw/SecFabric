package glpi

import (
	"fmt"
	"html"
	"net/http"
	"strconv"

	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/ticketpage"
)

// Called with the server mutex held.
func (s *server) servePage(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet || r.URL.Path != "/front/ticket.form.php" {
		return false
	}
	id := r.URL.Query().Get("id")
	row := s.tickets[id]
	if row == nil || row["is_deleted"] == true {
		ticketpage.Render(w, nil)
		return true
	}
	status, _ := row["status"].(map[string]any)
	label := text(status, "name")
	if label == "" {
		label = fmt.Sprint(status["id"])
	}
	// GLPI stores entity-encoded content. Decode once to plain text; the shared
	// template still escapes it, including any literal markup.
	ticket := &ticketpage.Ticket{Number: id, Title: text(row, "name"), Type: fmt.Sprint(row["type"]), Status: label, Priority: fmt.Sprint(row["priority"]), Created: text(row, "date_creation"), Updated: text(row, "date_mod"), Description: html.UnescapeString(text(row, "content"))}
	for id, entry := range s.followups[id] {
		sequence, _ := strconv.Atoi(id)
		ticket.Entries = append(ticket.Entries, ticketpage.Entry{At: text(entry, "date_creation"), Kind: "Follow-up", Body: html.UnescapeString(text(entry, "content")), Sequence: sequence})
	}
	ticketpage.Render(w, ticket)
	return true
}
