// Package auth implements local identities and opaque credentials.
package auth

import (
	"time"

	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type Config struct {
	PasswordMinLength                                             int
	SessionIdleTimeout, SessionAbsoluteTimeout, LoginLockDuration time.Duration
	LoginMaxFailures                                              int64
}
type Service struct {
	db             *gorm.DB
	config         Config
	now            func() time.Time
	verifyPassword func(hash, password string) bool
}
type User struct {
	ID                 int64      `json:"id"`
	Username           string     `json:"username"`
	DisplayName        string     `json:"displayName"`
	Email              string     `json:"email"`
	Status             string     `json:"status"`
	MustChangePassword bool       `json:"mustChangePassword"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	LastLoginAt        *time.Time `json:"lastLoginAt"`
}
type LoginResult struct {
	SessionToken string    `json:"-"`
	SessionID    int64     `json:"sessionId"`
	ExpiresAt    time.Time `json:"expiresAt"`
	User         User      `json:"user"`
}
type Me struct {
	User        User       `json:"user"`
	Permissions []string   `json:"permissions"`
	Scope       rbac.Scope `json:"scope"`
}
type Session struct {
	ID         int64      `json:"id"`
	IP         string     `json:"ip"`
	UserAgent  string     `json:"userAgent"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastSeenAt time.Time  `json:"lastSeenAt"`
	ExpiresAt  time.Time  `json:"expiresAt"`
	RevokedAt  *time.Time `json:"revokedAt"`
	Current    bool       `json:"current"`
}

func (s *Service) SessionIdleTimeout() time.Duration { return s.config.SessionIdleTimeout }
