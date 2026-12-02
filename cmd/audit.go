package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/dal"
	"github.com/spf13/cobra"
)

func auditCommand() *cobra.Command {
	command := &cobra.Command{Use: "audit", Short: "Export external audit anchors and verify the chain"}
	checkpoint := &cobra.Command{Use: "checkpoint", Short: "Print the verified current chain tail as JSON; store it externally", Args: cobra.NoArgs, RunE: runAuditCheckpoint}
	verify := &cobra.Command{Use: "verify", Short: "Verify the chain, optionally against a trusted external checkpoint", Args: cobra.NoArgs, RunE: runAuditVerify}
	verify.Flags().String("checkpoint", "", "Previously exported checkpoint JSON file")
	command.AddCommand(checkpoint, verify)
	return command
}

func withAudit(cmd *cobra.Command, run func(*audit.Service) error) error {
	c, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	database := c.Database()
	database.DisableMigrations = true
	db, err := dal.Open(database)
	if err != nil {
		return errors.New("open metadata database failed")
	}
	defer closeDB(db)
	return run(audit.New(db))
}

func runAuditCheckpoint(cmd *cobra.Command, _ []string) error {
	return withAudit(cmd, func(service *audit.Service) error {
		checkpoint, err := service.Checkpoint(cmd.Context())
		if err != nil {
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(checkpoint)
	})
}

func runAuditVerify(cmd *cobra.Command, _ []string) error {
	path, err := cmd.Flags().GetString("checkpoint")
	if err != nil {
		return err
	}
	return withAudit(cmd, func(service *audit.Service) error {
		result, err := verifyAudit(cmd, service, path)
		if err != nil {
			return err
		}
		if err := json.NewEncoder(cmd.OutOrStdout()).Encode(result); err != nil {
			return err
		}
		if !result.OK {
			return errors.New("audit chain verification failed")
		}
		return nil
	})
}

func verifyAudit(cmd *cobra.Command, service *audit.Service, path string) (audit.Verification, error) {
	if path == "" {
		return service.Verify(cmd.Context())
	}
	file, err := os.Open(path)
	if err != nil {
		return audit.Verification{}, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 4097))
	if err != nil || len(raw) > 4096 {
		return audit.Verification{}, errors.New("audit checkpoint must be at most 4096 bytes")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var checkpoint struct {
		ID   *int64     `json:"id"`
		Hash *string    `json:"hash"`
		TS   *time.Time `json:"ts"`
	}
	if err := decoder.Decode(&checkpoint); err != nil {
		return audit.Verification{}, errors.New("invalid audit checkpoint JSON")
	}
	if checkpoint.ID == nil || checkpoint.Hash == nil || checkpoint.TS == nil {
		return audit.Verification{}, errors.New("invalid audit checkpoint: id, hash and ts are required")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return audit.Verification{}, errors.New("invalid audit checkpoint trailing data")
	}
	return service.VerifyCheckpoint(cmd.Context(), audit.Checkpoint{ID: *checkpoint.ID, Hash: *checkpoint.Hash, TS: *checkpoint.TS})
}
