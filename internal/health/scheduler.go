// Package health coordinates periodic probes through a metadata database lease.
package health

import (
	"context"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/device"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Options struct {
	Interval    time.Duration
	Concurrency int
}
type Scheduler struct {
	db      *gorm.DB
	devices *device.Service
	options Options
	holder  string
}

func New(db *gorm.DB, devices *device.Service, o Options) *Scheduler {
	if o.Interval <= 0 {
		o.Interval = 5 * time.Minute
	}
	if o.Concurrency <= 0 {
		o.Concurrency = 8
	}
	return &Scheduler{db, devices, o, uuid.NewString()}
}
func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.options.Interval)
	defer ticker.Stop()
	for {
		_, _ = s.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (s *Scheduler) RunOnce(ctx context.Context) (bool, error) {
	now := time.Now().UTC()
	lease := model.Lease{Name: "scheduler:health", Holder: s.holder, ExpiresAt: now.Add(s.options.Interval)}
	acquired := s.db.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "name"}}, DoUpdates: clause.AssignmentColumns([]string{"holder", "expires_at"}), Where: clause.Where{Exprs: []clause.Expression{clause.Lte{Column: clause.Column{Table: "sf_lease", Name: "expires_at"}, Value: now}}}}).Create(&lease)
	if acquired.Error != nil {
		return false, acquired.Error
	}
	if acquired.RowsAffected == 0 {
		return false, nil
	}
	jobCtx, cancel := context.WithDeadline(ctx, lease.ExpiresAt)
	defer cancel()
	var rows []model.Device
	if err := s.db.WithContext(jobCtx).Where("enabled = ?", true).Find(&rows).Error; err != nil {
		return true, err
	}
	slots := make(chan struct{}, s.options.Concurrency)
	failures := make(chan error, len(rows))
	var group sync.WaitGroup
	for _, row := range rows {
		group.Add(1)
		go func(row model.Device) {
			defer group.Done()
			failures <- s.check(jobCtx, slots, row)
		}(row)
	}
	group.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			return true, err
		}
	}
	return true, nil
}
func (s *Scheduler) check(ctx context.Context, slots chan struct{}, row model.Device) error {
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	probeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	result := s.devices.ProbeRow(probeCtx, row)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return device.UpdateHealth(s.db.WithContext(ctx), row, result)
}
