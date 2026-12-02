// Package admin contains permission-checked metadata administration services.
package admin

import (
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/rbac"
)

type Service struct{ auth *auth.Service }

func New(service *auth.Service) *Service { return &Service{auth: service} }

type ListInput struct {
	Page, PageSize int
	Keyword        string
}
type Page[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
}
type CreateUserInput struct {
	Username, Password, DisplayName, Email string
	RoleIDs                                []int64
}
type UserCredential struct {
	User              auth.User `json:"user"`
	TemporaryPassword string    `json:"temporaryPassword,omitempty"`
}
type UpdateUserInput struct{ DisplayName, Email, Status *string }
type Role struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"displayName"`
	Description string    `json:"description"`
	Builtin     bool      `json:"builtin"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
type CreateRoleInput struct {
	Name, DisplayName, Description string
	Permissions                    []string
}
type UpdateRoleInput struct {
	DisplayName, Description *string
	Permissions              *[]string
}
type Binding struct {
	ID        int64          `json:"id"`
	UserID    int64          `json:"userId"`
	RoleID    int64          `json:"roleId"`
	Scope     *rbac.Selector `json:"scope"`
	CreatedAt time.Time      `json:"createdAt"`
}
type AuditFilter struct {
	ListInput
	From, To                                    *time.Time
	ActorID                                     *int64
	ActorName, Action, ResourceKind, ResourceID string
}
