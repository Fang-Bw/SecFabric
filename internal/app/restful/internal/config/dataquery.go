package config

import (
	"errors"
	"time"

	"github.com/JimWen/secfabric/internal/dataquery"
)

type DataQuery struct {
	Concurrency        int           `json:",default=16"`
	MaxRowsPerDevice   int           `json:",default=5000"`
	MaxRowsPerSearch   int           `json:",default=50000"`
	MaxSessionsPerUser int           `json:",default=10"`
	MaxSessionRows     int           `json:",default=250000"`
	MaxSessionBytes    int           `json:",default=268435456"`
	MaxExportRows      int           `json:",default=50000"`
	SessionTTL         time.Duration `json:",default=10m"`
	Timeout            time.Duration `json:",default=30s"`
	DeviceTimeout      time.Duration `json:",default=10s"`
	MaxTimeSpan        time.Duration `json:",default=720h"`
}

func (c DataQuery) Options() dataquery.Options {
	return dataquery.Options{Concurrency: c.Concurrency, MaxRowsPerDevice: c.MaxRowsPerDevice, MaxRowsPerSearch: c.MaxRowsPerSearch, MaxSessionsPerUser: c.MaxSessionsPerUser, MaxSessionRows: c.MaxSessionRows, MaxSessionBytes: c.MaxSessionBytes, MaxExportRows: c.MaxExportRows, SessionTTL: c.SessionTTL, Timeout: c.Timeout, DeviceTimeout: c.DeviceTimeout, MaxTimeSpan: c.MaxTimeSpan}
}
func (c DataQuery) Validate() error {
	if c.Concurrency < 1 || c.Concurrency > 128 || c.MaxRowsPerDevice < 1 || c.MaxRowsPerSearch < 1 || c.MaxSessionsPerUser < 1 || c.MaxSessionRows < 1 || c.MaxSessionBytes < 1 || c.MaxExportRows < 1 || c.SessionTTL <= 0 || c.Timeout <= 0 || c.DeviceTimeout <= 0 || c.MaxTimeSpan <= 0 {
		return errors.New("DataQuery limits and durations must be positive; concurrency cannot exceed 128")
	}
	return nil
}
