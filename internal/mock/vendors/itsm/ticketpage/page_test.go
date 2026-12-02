package ticketpage

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTimelineOrdersByTimeThenNumericSequence(t *testing.T) {
	w := httptest.NewRecorder()
	Render(w, &Ticket{Entries: []Entry{
		{At: "2026-10-29T12:00:01Z", Sequence: 1, Body: "last entry"},
		{At: "2026-10-29T12:00:00Z", Sequence: 12, Body: "second entry"},
		{At: "2026-10-29T12:00:00Z", Sequence: 2, Body: "first entry"},
	}})
	html := w.Body.String()
	require.Less(t, strings.Index(html, "first entry"), strings.Index(html, "second entry"))
	require.Less(t, strings.Index(html, "second entry"), strings.Index(html, "last entry"))
	require.NotContains(t, html, "<script")
	require.NotContains(t, html, "src=")
	require.NotContains(t, html, "href=")
}
