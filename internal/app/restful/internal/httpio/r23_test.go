package httpio

import (
	"github.com/JimWen/secfabric/internal/app/restful/internal/types"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbeddedDispatchRequestKeepsHeaderOutsideJSON(t *testing.T) {
	request := httptest.NewRequest("POST", "/oapi/v1/dispatches", strings.NewReader(`{"kind":"event","event":{"host_ip":"192.0.2.10"},"reason":"Investigate event","idempotencyKey":"body-key"}`))
	request.Header.Set("Idempotency-Key", "header-key")
	var input types.OAPIDispatchRequest
	require.NoError(t, Parse(request, &input))
	require.Equal(t, "header-key", input.HeaderIdempotencyKey)
	require.Equal(t, "body-key", input.IdempotencyKey)
	require.Equal(t, "192.0.2.10", input.Event["host_ip"])
	for _, body := range []string{`{"event":{},"HeaderIdempotencyKey":"injected"}`, `{"event":{},"headerIdempotencyKey":"injected"}`, `{"reason":"missing event"}`} {
		require.Error(t, Parse(httptest.NewRequest("POST", "/oapi/v1/dispatches", strings.NewReader(body)), new(types.OAPIDispatchRequest)))
	}
}
func TestEmbeddedRuleBodyCannotOverwritePath(t *testing.T) {
	body := `{"id":2,"name":"injected"}`
	request := httptest.NewRequest("PUT", "/api/v1/dispatch-rules/1", strings.NewReader(body))
	request = pathvar.WithVars(request, map[string]string{"id": "1"})
	var input types.UpdateDispatchRuleRequest
	require.Error(t, Parse(request, &input))
	require.EqualValues(t, 1, input.ID)
}
