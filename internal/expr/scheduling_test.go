package expr

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLowCostExpressionSurvivesSchedulerPause(t *testing.T) {
	for _, stage := range []Stage{Request, Authentication, LoginResponse, Signature, Response, Binding, Verification, DataPushdown} {
		t.Run(string(stage), func(t *testing.T) {
			e := New(Options{Now: func() time.Time { time.Sleep(120 * time.Millisecond); return time.Unix(1800000000, 0) }})
			p, err := e.Compile(stage, "1 + 2")
			require.NoError(t, err)
			got, err := p.Eval(context.Background(), nil)
			require.NoError(t, err)
			require.Equal(t, int64(3), got)
		})
	}
}
