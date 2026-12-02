package audit_test

import (
	"testing"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/stretchr/testify/require"
)

func TestCheckpointAcceptsAppendAndDetectsDeletedOrReplacedTail(t *testing.T) {
	for _, attack := range []string{"delete-tail", "replace-tail", "delete-all"} {
		t.Run(attack, func(t *testing.T) {
			db := auditDB(t)
			s := audit.New(db)
			require.NoError(t, s.Record(t.Context(), event()))
			require.NoError(t, s.Record(t.Context(), event()))
			anchor, err := s.Checkpoint(t.Context())
			require.NoError(t, err)
			require.EqualValues(t, 2, anchor.ID)
			require.Len(t, anchor.Hash, 64)
			require.Equal(t, event().TS, anchor.TS)
			require.NoError(t, s.Record(t.Context(), event()))
			verified, err := s.VerifyCheckpoint(t.Context(), anchor)
			require.NoError(t, err)
			require.True(t, verified.OK)
			require.EqualValues(t, 3, verified.Checked)
			require.NoError(t, db.Exec("DELETE FROM sf_audit_log WHERE id >= 2").Error)
			if attack == "replace-tail" {
				ev := event()
				ev.Action = "replacement"
				require.NoError(t, s.Record(t.Context(), ev))
				require.NoError(t, db.Exec("UPDATE sf_audit_log SET id = 2 WHERE id > 2").Error)
			}
			if attack == "delete-all" {
				require.NoError(t, db.Exec("DELETE FROM sf_audit_log").Error)
			}
			plain, err := s.Verify(t.Context())
			require.NoError(t, err)
			require.True(t, plain.OK, "a self-consistent rewritten chain needs an external anchor")
			verified, err = s.VerifyCheckpoint(t.Context(), anchor)
			require.NoError(t, err)
			require.False(t, verified.OK)
			require.Equal(t, anchor.ID, verified.BrokenAt)
		})
	}
}

func TestCheckpointEmptyChainAndInvalidAnchor(t *testing.T) {
	s := audit.New(auditDB(t))
	anchor, err := s.Checkpoint(t.Context())
	require.NoError(t, err)
	require.Zero(t, anchor.ID)
	require.Empty(t, anchor.Hash)
	require.True(t, anchor.TS.IsZero())
	verified, err := s.VerifyCheckpoint(t.Context(), anchor)
	require.NoError(t, err)
	require.True(t, verified.OK)
	require.NoError(t, s.Record(t.Context(), event()))
	verified, err = s.VerifyCheckpoint(t.Context(), anchor)
	require.NoError(t, err)
	require.True(t, verified.OK)
	anchor.ID = 1
	_, err = s.VerifyCheckpoint(t.Context(), anchor)
	require.Error(t, err)
}
