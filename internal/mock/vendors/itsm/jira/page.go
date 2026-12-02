package jira

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/JimWen/secfabric/internal/mock/vendors/itsm/ticketpage"
)

// Called with the server mutex held, like all other Jira routes.
func (s *server) servePage(w http.ResponseWriter, r *http.Request) bool {
	key, ok := strings.CutPrefix(r.URL.Path, "/browse/")
	if r.Method != http.MethodGet || !ok || key == "" || strings.Contains(key, "/") {
		return false
	}
	issue := s.issues[key]
	if issue == nil {
		ticketpage.Render(w, nil)
		return true
	}
	f := issue["fields"].(map[string]any)
	ticket := &ticketpage.Ticket{Number: key, Title: text(f, "summary"), Type: nested(f, "issuetype", "name"), Status: nested(f, "status", "name"), Priority: nested(f, "priority", "name"), Group: text(f, "customfield_10001"), Assignee: assigneeLabel(f), Created: text(f, "created"), Updated: text(f, "updated"), Description: plainText(f["description"])}
	for id, entry := range s.comments[key] {
		sequence, _ := strconv.Atoi(id)
		ticket.Entries = append(ticket.Entries, ticketpage.Entry{At: text(entry, "created"), Kind: "Comment", Body: plainText(entry["body"]), Sequence: sequence})
	}
	ticketpage.Render(w, ticket)
	return true
}
func assigneeLabel(fields map[string]any) string {
	for _, key := range []string{"displayName", "accountId", "name"} {
		if label := nested(fields, "assignee", key); label != "" {
			return label
		}
	}
	return ""
}

// Cloud's supported ADF paragraphs become plain text; DC wiki text is never HTML.
func plainText(value any) string {
	if value, ok := value.(string); ok {
		return value
	}
	doc, _ := value.(map[string]any)
	paragraphs, _ := doc["content"].([]any)
	lines := make([]string, 0, len(paragraphs))
	for _, paragraph := range paragraphs {
		lines = append(lines, paragraphText(paragraph))
	}
	return strings.Join(lines, "\n")
}
func paragraphText(value any) string {
	paragraph, _ := value.(map[string]any)
	nodes, _ := paragraph["content"].([]any)
	var out strings.Builder
	for _, value := range nodes {
		node, _ := value.(map[string]any)
		out.WriteString(text(node, "text"))
	}
	return out.String()
}
