package executor

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestR26DialTimeoutRemainsUncertain(t *testing.T) {
	require.True(t, requestMayHaveWritten(&net.OpError{Op: "dial", Net: "tcp", Err: context.DeadlineExceeded}))
}
