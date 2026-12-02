package auth

import (
	"context"
	"time"

	"github.com/JimWen/secfabric/internal/dal/model"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func (s *Service) sessionPrincipal(tx *gorm.DB, session model.Session) (*rbac.Principal, error) {
	now := s.Now()
	if session.RevokedAt != nil || !now.Before(session.ExpiresAt) || !now.Before(session.LastSeenAt.Add(s.config.SessionIdleTimeout)) {
		return nil, Unauthenticated()
	}
	p, err := s.resolveUser(tx, session.UserID)
	if err != nil {
		return nil, err
	}
	p.Kind = rbac.KindSession
	p.SessionID = session.ID
	return p, nil
}
func (s *Service) AuthenticateSession(ctx context.Context, secret string) (*rbac.Principal, error) {
	if !validOpaque(secret) {
		return nil, Unauthenticated()
	}
	db := s.db.WithContext(ctx)
	var session model.Session
	if err := db.Where("token_hash = ?", tokenHash(secret)).First(&session).Error; err != nil {
		return nil, SafeError(missingAs(err, Unauthenticated()))
	}
	principal, err := s.sessionPrincipal(db, session)
	if err != nil {
		return nil, SafeError(err)
	}
	interval := min(sessionActivityInterval, s.config.SessionIdleTimeout/2)
	if s.Now().Sub(session.LastSeenAt) < interval {
		return principal, nil
	}
	err = s.Transaction(ctx, func(tx *gorm.DB) error {
		// Revalidate after acquiring the identity lock: a concurrent request may
		// have touched, revoked, or expired this session since the read above.
		if err := tx.First(&session, session.ID).Error; err != nil {
			return missingAs(err, Unauthenticated())
		}
		principal, err = s.sessionPrincipal(tx, session)
		if err != nil {
			return err
		}
		now := s.Now()
		if now.Sub(session.LastSeenAt) < interval {
			return nil
		}
		return tx.Model(&session).Update("last_seen_at", now).Error
	})
	if err != nil {
		return nil, err
	}
	return principal, nil
}

const sessionActivityInterval = time.Minute

func (s *Service) Current(ctx context.Context) (Me, error) {
	var result Me
	err := s.WithActor(ctx, "", true, func(tx *gorm.DB, p *rbac.Principal) error {
		var user model.User
		if err := tx.First(&user, p.UserID).Error; err != nil {
			return err
		}
		result = Me{PublicUser(user), p.Permissions.List(), p.Scope}
		return nil
	})
	return result, err
}
func (s *Service) ChangePassword(ctx context.Context, currentPassword, newPassword string) error {
	return s.WithActor(ctx, "", true, func(tx *gorm.DB, p *rbac.Principal) error {
		var user model.User
		if err := tx.First(&user, p.UserID).Error; err != nil {
			return err
		}
		if !CheckPassword(user.PasswordHash, currentPassword) {
			return Unauthenticated()
		}
		if newPassword == currentPassword {
			return Invalid("New password must differ from current password")
		}
		if err := s.ValidatePassword(user.Username, newPassword); err != nil {
			return err
		}
		hash, err := HashPassword(newPassword)
		if err != nil {
			return Invalid("Password must contain between 1 and 1024 bytes")
		}
		if err := tx.Model(&user).Updates(map[string]any{"password_hash": hash, "must_change_password": false, "failed_attempts": 0, "locked_until": nil, "updated_at": s.Now()}).Error; err != nil {
			return err
		}
		if err := s.RevokeCredentialsTx(tx, user.ID, p.SessionID); err != nil {
			return err
		}
		return s.RecordTx(ctx, tx, p, "auth.password.change", "user", user.ID, "success")
	})
}

// RevokeCredentialsTx revokes every API token and all sessions except keepSession.
// Password changes preserve only their calling session; resets preserve none.
func (s *Service) RevokeCredentialsTx(tx *gorm.DB, userID, keepSession int64) error {
	if err := tx.Model(&model.Session{}).Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, keepSession).Update("revoked_at", s.Now()).Error; err != nil {
		return err
	}
	return tx.Model(&model.APIToken{}).Where("user_id = ? AND revoked_at IS NULL", userID).Update("revoked_at", s.Now()).Error
}
func (s *Service) Logout(ctx context.Context) error {
	return s.WithActor(ctx, "", true, func(tx *gorm.DB, p *rbac.Principal) error {
		if p.Kind != rbac.KindSession {
			return Invalid("Logout requires a session")
		}
		if err := tx.Model(&model.Session{}).Where("id = ?", p.SessionID).Update("revoked_at", s.Now()).Error; err != nil {
			return err
		}
		return s.RecordTx(ctx, tx, p, "auth.logout", "session", p.SessionID, "success")
	})
}
func (s *Service) Sessions(ctx context.Context) ([]Session, error) {
	result := []Session{}
	err := s.WithActor(ctx, "", false, func(tx *gorm.DB, p *rbac.Principal) error {
		var rows []model.Session
		if err := tx.Where("user_id = ?", p.UserID).Order("id DESC").Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			result = append(result, Session{row.ID, row.IP, row.UserAgent, row.CreatedAt, row.LastSeenAt, row.ExpiresAt, row.RevokedAt, row.ID == p.SessionID})
		}
		return nil
	})
	return result, err
}
func (s *Service) RevokeSession(ctx context.Context, id int64) error {
	return s.WithActor(ctx, "", false, func(tx *gorm.DB, p *rbac.Principal) error {
		var session model.Session
		if err := tx.Where("id = ? AND user_id = ?", id, p.UserID).First(&session).Error; err != nil {
			return missingAs(err, NotFound())
		}
		if err := tx.Model(&session).Update("revoked_at", s.Now()).Error; err != nil {
			return err
		}
		return s.RecordTx(ctx, tx, p, "session.revoke", "session", id, "success")
	})
}
