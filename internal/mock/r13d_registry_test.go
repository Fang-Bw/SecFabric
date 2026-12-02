package mock

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegistrationRejectsDuplicateAndInvalidEntries(t *testing.T) {
	build := func(Options) http.Handler { return http.NotFoundHandler() }
	require.Panics(t, func() { Register(Definition{ID: "demo/demo-hids"}, build) })
	require.Panics(t, func() { Register(Definition{ID: "../invalid"}, build) })
	require.Panics(t, func() { Register(Definition{ID: "test/no-handler"}, nil) })
	list := List()
	for i := 1; i < len(list); i++ {
		require.Less(t, list[i-1].ID, list[i].ID)
	}
}
