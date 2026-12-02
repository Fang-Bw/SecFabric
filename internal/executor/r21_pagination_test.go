package executor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/pkgspec"
	"github.com/stretchr/testify/require"
)

func TestExplicitPaginationContinuesAcrossACLFilteredPages(t *testing.T) {
	for _, tc := range []struct {
		name               string
		pages, limit, want int
		truncated          bool
	}{
		{"complete", 5, 0, 2, false}, {"exact limit", 5, 2, 2, false}, {"bounded pages", 2, 0, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				rows := []any{}
				switch r.URL.Query().Get("offset") {
				case "0":
					rows = append(rows, map[string]any{"id": "first"})
					w.Header().Set("Link", "<https://example.invalid/untrusted>; rel=\"next\"")
				case "2":
					w.Header().Set("Link", "<https://example.invalid/untrusted>; rel=\"next\"")
				case "4":
					rows = append(rows, map[string]any{"id": "last"})
				default:
					t.Errorf("unexpected offset %s", r.URL.RawQuery)
				}
				writeJSON(w, map[string]any{"items": rows})
			}))
			defer s.Close()
			p := testPackage(pkgspec.Auth{Type: "none"})
			require.NoError(t, json.Unmarshal([]byte(`{"type":"offset","pageSize":2,"hasMore":"has(resp.headers.link) && resp.headers.link.contains('rel=\"next\"')"}`), &p.Operations[0].Pagination))
			p.Operations[0].Pagination.MaxPages = tc.pages
			p.Operations[0].Response.Items = "resp.body.items"
			e := engine()
			defer e.Close()
			r, err := e.Invoke(context.Background(), testDevice(p, s.URL), "test.read", nil, WithLimit(tc.limit))
			require.NoError(t, err)
			require.Len(t, r.Items, tc.want)
			require.Equal(t, tc.truncated, r.Truncated)
		})
	}
}
