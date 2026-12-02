package glpi

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/JimWen/secfabric/internal/capability/runner"
	"github.com/stretchr/testify/require"
)

func TestPageDecodesPackageContentOnceBeforeEscaping(t *testing.T) {
	h := New(42, "fake-glpi-secret")
	executor, device := testDeviceWithHandler(t, h)
	r := runner.New(executor)
	ctx := context.Background()
	const content = "<script>unsafe()</script> & literal &lt;tag&gt;"
	created, err := r.Apply(ctx, device, "ticket.create", map[string]any{"title": "Page encoding", "description": content, "type": "incident", "priority": "p2", "reason": "Test page encoding"}, nil)
	require.NoError(t, err)
	id := created.Output.(map[string]any)["ticket_id"].(string)
	_, err = r.Apply(ctx, device, "ticket.comment", map[string]any{"ticket_id": id, "body": "Comment " + content, "visibility": "internal", "reason": "Test page encoding"}, nil)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://mock/front/ticket.form.php?id="+id, nil))
	require.Equal(t, 200, w.Code)
	require.Contains(t, w.Body.String(), "&lt;script&gt;unsafe()&lt;/script&gt; &amp; literal &amp;lt;tag&amp;gt;")
	require.Contains(t, w.Body.String(), "Comment &lt;script&gt;unsafe()&lt;/script&gt;")
	require.NotContains(t, w.Body.String(), "<script>")
	require.NotContains(t, w.Body.String(), "&amp;lt;script&amp;gt;")
}
