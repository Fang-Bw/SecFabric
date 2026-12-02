package audit

import (
	"context"
	"encoding/hex"
	"errors"
	"time"
)

// Checkpoint is an external trust anchor. Keep it outside the metadata database
// and protect its integrity; an attacker able to rewrite both can replace a chain.
// The zero value anchors an empty chain and cannot detect removal of later rows.
type Checkpoint struct {
	ID   int64     `json:"id"`
	Hash string    `json:"hash"`
	TS   time.Time `json:"ts"`
}

func (s *Service) Checkpoint(ctx context.Context) (Checkpoint, error) {
	verified, tail, err := s.verifySnapshot(ctx, nil)
	if err != nil {
		return Checkpoint{}, err
	}
	if !verified.OK {
		return Checkpoint{}, errors.New("audit chain verification failed; checkpoint not exported")
	}
	return tail, nil
}

// VerifyCheckpoint verifies the whole current chain and the anchored record in
// one ordered snapshot. Legitimate appends after the anchor remain valid.
func (s *Service) VerifyCheckpoint(ctx context.Context, anchor Checkpoint) (Verification, error) {
	if err := anchor.validate(); err != nil {
		return Verification{}, err
	}
	result, _, err := s.verifySnapshot(ctx, &anchor)
	return result, err
}

func (c Checkpoint) validate() error {
	if c.ID == 0 && c.Hash == "" && c.TS.IsZero() {
		return nil
	}
	hash, err := hex.DecodeString(c.Hash)
	if c.ID <= 0 || c.TS.IsZero() || err != nil || len(hash) != 32 {
		return errors.New("invalid audit checkpoint: expected positive id, SHA-256 hash and timestamp")
	}
	return nil
}
