package auth

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/stretchr/testify/require"
)

func TestLoginPasswordWorkDoesNotBlockReadOnlyRequest(t *testing.T) {
	f := setup(t)
	f.bootstrap(t)
	actor, _ := f.login(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	f.s.verifyPassword = func(hash, password string) bool {
		close(entered)
		<-release
		return CheckPassword(hash, password)
	}
	loginDone := make(chan error, 1)
	go func() { _, err := f.s.Login(context.Background(), "admin", fakePassword); loginDone <- err }()
	<-entered
	readDone := make(chan error, 1)
	go func() { _, err := f.s.Current(actor); readDone <- err }()
	select {
	case err := <-readDone:
		require.NoError(t, err)
	case <-time.After(time.Second):
		unblock()
		<-loginDone
		<-readDone
		t.Fatal("read-only current-user request blocked by password work")
	}
	unblock()
	require.NoError(t, <-loginDone)
}

func TestLoginRechecksIdentityAfterPasswordWork(t *testing.T) {
	for _, change := range []string{"lock", "disable", "password", "delete"} {
		t.Run(change, func(t *testing.T) {
			f := setup(t)
			f.bootstrap(t)
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			defer unblock()
			f.s.verifyPassword = func(hash, password string) bool {
				close(entered)
				<-release
				return CheckPassword(hash, password)
			}
			loginDone := make(chan error, 1)
			go func() { _, err := f.s.Login(context.Background(), "admin", fakePassword); loginDone <- err }()
			<-entered
			changed := make(chan error, 1)
			go func() {
				db := f.db.Model(&model.User{}).Where("username = ?", "admin")
				var err error
				switch change {
				case "lock":
					err = db.Update("locked_until", f.now.Add(time.Minute)).Error
				case "disable":
					err = db.Update("status", "disabled").Error
				case "password":
					err = db.Update("password_hash", "fake-reset-hash").Error
				case "delete":
					err = db.Delete(&model.User{}).Error
				}
				changed <- err
			}()
			select {
			case err := <-changed:
				require.NoError(t, err)
			case <-time.After(time.Second):
				unblock()
				<-loginDone
				<-changed
				t.Fatal("identity mutation blocked by password work")
			}
			unblock()
			require.EqualError(t, <-loginDone, Unauthenticated().Error())
			var count int64
			require.NoError(t, f.db.Model(&model.Session{}).Count(&count).Error)
			require.Zero(t, count, "stale password verification must not issue a session")
		})
	}
}

func TestLoginDummyPasswordWorkRunsOutsideTransaction(t *testing.T) {
	for _, state := range []string{"missing", "disabled", "locked"} {
		t.Run(state, func(t *testing.T) {
			f := setup(t)
			f.bootstrap(t)
			username := "admin"
			if state == "missing" {
				username = "missing"
			}
			if state == "disabled" {
				require.NoError(t, f.db.Model(&model.User{}).Where("username = ?", username).Update("status", "disabled").Error)
			}
			if state == "locked" {
				require.NoError(t, f.db.Model(&model.User{}).Where("username = ?", username).Update("locked_until", f.now.Add(time.Minute)).Error)
			}
			pool, err := f.db.DB()
			require.NoError(t, err)
			calls := 0
			f.s.verifyPassword = func(hash, _ string) bool {
				calls++
				require.Empty(t, hash, "ineligible identities must use the dummy calculation")
				require.Zero(t, pool.Stats().InUse, "dummy password work must release the database connection")
				return false
			}
			_, err = f.s.Login(context.Background(), username, fakePassword)
			require.EqualError(t, err, Unauthenticated().Error())
			require.Equal(t, 1, calls)
		})
	}
}
