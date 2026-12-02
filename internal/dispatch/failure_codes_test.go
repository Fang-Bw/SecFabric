package dispatch

import (
	"testing"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
)

func TestR26DispatchPreservesPlatformFailureCodes(t *testing.T) {
	for _, code := range []string{"SF_UPSTREAM_FORBIDDEN", "SF_UPSTREAM_NOT_FOUND", "SF_UPSTREAM_UNAVAILABLE", "SF_UPSTREAM_ERROR", "SF_UPSTREAM_PROTOCOL", "SF_UPSTREAM_AUTH", "SF_EXECUTION_FAILED", "SF_OUTPUT_SCHEMA"} {
		t.Run(code, func(t *testing.T) {
			row := model.DispatchRecord{Result: "failed", FailureCode: code}
			record := recordDTO(row)
			require.Equal(t, code, record.FailureCode)
			require.NotEmpty(t, record.FailureMessage)
			match := recordMatch(Match{}, row)
			require.Equal(t, code, match.FailureCode)
			require.Equal(t, record.FailureMessage, match.FailureMessage)
		})
	}
}
