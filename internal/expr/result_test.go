package expr

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResultStagesRejectHTTPResponseWithMigrationHint(t *testing.T) {
	for _, stage := range []Stage{Verification, Assertion} {
		t.Run(string(stage), func(t *testing.T) { checkResultStage(t, stage) })
	}
}

func checkResultStage(t *testing.T, stage Stage) {
	t.Helper()
	e := fixedEngine()
	for _, source := range []string{"resp.data.ok", "has(resp.data.ok)", "resp['data'].ok", "result.data.ok && resp.status == 200"} {
		_, err := e.Compile(stage, source)
		require.ErrorContains(t, err, "`resp` is only available in response mapping; use `result` here", source)
	}
	program, err := e.Compile(stage, "result.data.ok && result.status == 200")
	require.NoError(t, err)
	value, err := program.Eval(context.Background(), map[string]any{"result": map[string]any{"data": map[string]any{"ok": true}, "status": 200}})
	require.NoError(t, err)
	require.Equal(t, true, value)
	for _, source := range []string{"'resp.data.ok'", "true // resp.data.ok", "[true].exists(resp, resp)"} {
		_, err := e.Compile(stage, source)
		require.NoError(t, err, source)
	}
	_, err = e.Compile(stage, "result.data.ok && secret.password != ''")
	require.Error(t, err)
}

func TestHTTPResponseStagesRemainDistinctFromResult(t *testing.T) {
	e := fixedEngine()
	for _, stage := range []Stage{Response, LoginResponse} {
		_, err := e.Compile(stage, "resp.status == 200 && has(resp.body)")
		require.NoError(t, err)
		_, err = e.Compile(stage, "result.status == 200")
		require.Error(t, err)
	}
}

func TestResultMappingPreservesJSONNull(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   any
	}{
		{"null", nil},
		{"{'value': null, 'items': [null]}", map[string]any{"value": nil, "items": []any{nil}}},
		{"jsonCompact({'value': null, 'items': [null]})", `{"items":[null],"value":null}`},
	} {
		p, err := fixedEngine().Compile(Response, tc.source)
		require.NoError(t, err)
		got, err := p.Eval(context.Background(), nil)
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
	}
}
