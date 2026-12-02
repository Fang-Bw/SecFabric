package pkgtest

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunnerRetainsInvocationErrorWhenMockVerificationFails(t *testing.T) {
	for _, expectSuccess := range []bool{true, false} {
		name := "unexpected invocation error"
		if !expectSuccess {
			name = "expected invocation error with unused mock"
		}
		t.Run(name, func(t *testing.T) {
			p := runnerPackage()
			p.Operations[0].Request.Path = "/read/${input['fake-secret']}"
			p.Cases[0].Mock[0].Match.Path = "/read/fake-secret"
			p.Cases[0].Expect.Success = expectSuccess
			p.Cases[0].Expect.Code = "SF_EXPR_EVAL"

			report := Run(context.Background(), p, "")
			require.False(t, report.Success)
			require.Len(t, report.Cases, 1)
			message := report.Cases[0].Message
			require.Contains(t, message, "SF_EXPR_EVAL")
			require.Contains(t, message, "no such key")
			require.Contains(t, message, "unused rule 0")
			require.Contains(t, message, "/read/***")
			require.NotContains(t, message, "fake-secret")
		})
	}
}
