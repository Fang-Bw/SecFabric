package auth

import (
	"context"
	"errors"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"golang.org/x/crypto/argon2"
	"gorm.io/gorm"
)

func (s *Service) Login(ctx context.Context, username, password string) (LoginResult, error) {
	// Impossible lengths never read or mutate account-specific state.
	if len(password) > 1024 {
		return s.anonymousLoginFailure(ctx)
	}
	var user model.User
	err := s.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.verifyPassword("", password)
		return s.anonymousLoginFailure(ctx)
	}
	if err != nil {
		return LoginResult{}, SafeError(err)
	}
	eligible := s.loginEligible(user)
	hash := user.PasswordHash
	if !eligible {
		hash = ""
	}
	// Neither real nor dummy Argon2 work holds a database connection or lock.
	matched := s.verifyPassword(hash, password)
	return s.finishLogin(ctx, user, eligible, matched)
}

func (s *Service) anonymousLoginFailure(ctx context.Context) (LoginResult, error) {
	err := s.Transaction(ctx, func(tx *gorm.DB) error {
		return s.RecordTx(ctx, tx, nil, "auth.login", "user", 0, "failure")
	})
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{}, Unauthenticated()
}

func (s *Service) loginEligible(user model.User) bool {
	return user.Status == "active" && (user.LockedUntil == nil || !s.Now().Before(*user.LockedUntil))
}

func (s *Service) finishLogin(ctx context.Context, observed model.User, eligible, matched bool) (LoginResult, error) {
	var result LoginResult
	err := s.Transaction(ctx, func(tx *gorm.DB) error {
		var user model.User
		err := tx.First(&user, observed.ID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return s.RecordTx(ctx, tx, nil, "auth.login", "user", 0, "failure")
		}
		if err != nil {
			return err
		}
		actor := &rbac.Principal{UserID: user.ID, Username: user.Username, Kind: "user"}
		// A lock, disable, or password reset may have completed during Argon2 work.
		// A dummy calculation must never become eligible after a concurrent unlock.
		if !eligible || !s.loginEligible(user) || user.PasswordHash != observed.PasswordHash {
			return s.RecordTx(ctx, tx, actor, "auth.login", "user", user.ID, "failure")
		}
		if !matched {
			return s.failedLogin(ctx, tx, user, actor)
		}
		result, err = s.issueSession(ctx, tx, user, actor)
		return err
	})
	if err != nil {
		return LoginResult{}, err
	}
	if result.SessionToken == "" {
		return LoginResult{}, Unauthenticated()
	}
	return result, nil
}

func (s *Service) issueSession(ctx context.Context, tx *gorm.DB, user model.User, actor *rbac.Principal) (LoginResult, error) {
	secret, err := RandomSecret()
	if err != nil {
		return LoginResult{}, err
	}
	info, now := RequestInfoFromContext(ctx), s.Now()
	session := model.Session{UserID: user.ID, TokenHash: tokenHash(secret), IP: info.IP, UserAgent: info.UserAgent, CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(s.config.SessionAbsoluteTimeout)}
	if err := tx.Create(&session).Error; err != nil {
		return LoginResult{}, err
	}
	if err := tx.Model(&user).Updates(map[string]any{"failed_attempts": 0, "locked_until": nil, "last_login_at": now, "updated_at": now}).Error; err != nil {
		return LoginResult{}, err
	}
	if err := s.RecordTx(ctx, tx, actor, "auth.login", "user", user.ID, "success"); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{secret, session.ID, session.ExpiresAt, PublicUser(user)}, nil
}

func dummyPassword(password string) {
	if len(password) > 1024 {
		password = ""
	}
	_ = argon2.IDKey([]byte(password), make([]byte, 16), 3, 64*1024, 2, 32)
}

// An empty hash performs the same-cost dummy calculation without authenticating.
func verifyLoginPassword(hash, password string) bool {
	if hash == "" {
		dummyPassword(password)
		return false
	}
	return CheckPassword(hash, password)
}

func (s *Service) failedLogin(ctx context.Context, tx *gorm.DB, user model.User, p *rbac.Principal) error {
	// Expired locks start a new failure window; otherwise increment atomically.
	updates := map[string]any{"failed_attempts": gorm.Expr("CASE WHEN locked_until IS NOT NULL THEN 1 ELSE failed_attempts + 1 END"), "locked_until": nil, "updated_at": s.Now()}
	if err := tx.Model(&user).Updates(updates).Error; err != nil {
		return err
	}
	if err := tx.First(&user, user.ID).Error; err != nil {
		return err
	}
	locked := user.FailedAttempts >= s.config.LoginMaxFailures
	if locked {
		if err := tx.Model(&user).Update("locked_until", s.Now().Add(s.config.LoginLockDuration)).Error; err != nil {
			return err
		}
	}
	if err := s.RecordTx(ctx, tx, p, "auth.login", "user", user.ID, "failure"); err != nil {
		return err
	}
	if locked {
		return s.RecordTx(ctx, tx, p, "auth.lock", "user", user.ID, "success")
	}
	return nil
}
