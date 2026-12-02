// Package lease serializes work across replicas with expiring, renewed DB leases.
package lease

import (
	"context"
	"errors"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrLost = errors.New("database lease lost")

func Acquire(ctx context.Context, db *gorm.DB, name, holder string, ttl time.Duration) (bool, error) {
	now := time.Now().UTC()
	row := model.Lease{Name: name, Holder: holder, ExpiresAt: now.Add(ttl)}
	q := db.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "name"}}, DoUpdates: clause.AssignmentColumns([]string{"holder", "expires_at"}), Where: clause.Where{Exprs: []clause.Expression{clause.Lte{Column: clause.Column{Table: "sf_lease", Name: "expires_at"}, Value: now}}}}).Create(&row)
	return q.RowsAffected > 0, q.Error
}

// With waits for ownership, renews it while work runs, cancels work on loss and
// waits for the renewal worker before releasing. Holders are unique per attempt.
func With(ctx context.Context, db *gorm.DB, name string, ttl time.Duration, fn func(context.Context) error) (result error) {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	holder := uuid.NewString()
	for {
		ok, err := Acquire(ctx, db, name, holder, ttl)
		if err != nil {
			return err
		}
		if ok {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		err := db.WithContext(cleanup).Where("name = ? AND holder = ?", name, holder).Delete(&model.Lease{}).Error
		result = errors.Join(result, err)
	}()
	work, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		err := renew(work, db, name, holder, ttl)
		if err != nil {
			cancel()
		}
		done <- err
	}()
	err := fn(work)
	cancel()
	renewErr := <-done
	if renewErr != nil {
		return renewErr
	}
	return err
}

func renew(ctx context.Context, db *gorm.DB, name, holder string, ttl time.Duration) error {
	ticker := time.NewTicker(max(ttl/3, time.Millisecond))
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
		now := time.Now().UTC()
		q := db.WithContext(ctx).Model(&model.Lease{}).Where("name = ? AND holder = ? AND expires_at > ?", name, holder, now).Update("expires_at", now.Add(ttl))
		if ctx.Err() != nil {
			return nil
		}
		if q.Error != nil || q.RowsAffected != 1 {
			return ErrLost
		}
	}
}
