package dispatch

import (
	"strings"
	"testing"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestR26ReasonBoundaryTrimsBeforeCharacterAndByteLimits(t *testing.T) {
	for name, reason := range map[string]string{"ascii": strings.Repeat("a", 4096), "multibyte": strings.Repeat("中", 1365) + "a"} {
		t.Run(name, func(t *testing.T) {
			f := newEngineFixture(t, testutil.Setup(t))
			req := event(1)
			for _, invalid := range []string{" " + reason + "a ", "  中危  "} {
				req.Reason = invalid
				_, err := f.service.Execute(f.Context, req)
				var safe *auth.Error
				require.ErrorAs(t, err, &safe)
				require.Equal(t, 400, safe.Status)
				require.Equal(t, "SF_GUARD_REASON", safe.Code)
			}
			var count int64
			require.NoError(t, f.DB.Model(&model.DispatchRecord{}).Count(&count).Error)
			require.Zero(t, count)
			req.Reason = " " + reason + " "
			out, err := f.service.Execute(f.Context, req)
			require.NoError(t, err)
			require.Equal(t, "created", out.Matches[0].Result)
			require.Equal(t, reason, out.Matches[0].Ticket["reason"])
			var change model.Change
			require.NoError(t, f.DB.First(&change, out.Matches[0].ChangeID).Error)
			require.Equal(t, reason, change.Reason)
		})
	}
}
