// Package ticketpage renders the read-only pages of the synthetic ITSM mocks.
package ticketpage

import (
	"bytes"
	"cmp"
	_ "embed"
	"html/template"
	"net/http"
	"slices"
)

type Entry struct {
	At, Kind, Author, Body string
	Sequence               int
}

type Ticket struct {
	Number, Title, Type, Status, Priority          string
	Group, Assignee, Created, Updated, Description string
	Entries                                        []Entry
}

//go:embed page.html
var pageHTML string
var pageTemplate = template.Must(template.New("ticket").Parse(pageHTML))

// Render never treats ticket content as markup. A nil ticket is a HTML 404.
func Render(w http.ResponseWriter, ticket *Ticket) {
	status := http.StatusOK
	if ticket == nil {
		status = http.StatusNotFound
	} else {
		slices.SortStableFunc(ticket.Entries, func(a, b Entry) int {
			if order := cmp.Compare(a.At, b.At); order != 0 {
				return order
			}
			return cmp.Compare(a.Sequence, b.Sequence)
		})
	}
	var body bytes.Buffer
	if err := pageTemplate.Execute(&body, ticket); err != nil {
		http.Error(w, "Unable to render demo ticket", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(body.Bytes())
}
