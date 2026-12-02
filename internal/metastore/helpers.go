// Package metastore shares metadata boundary helpers across domain services.
package metastore

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/JimWen/secfabric/internal/audit"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

func Error(status int, code, message string) error {
	return &auth.Error{Code: code, Message: message, Status: status}
}
func Require(ctx context.Context, permission string) (*rbac.Principal, error) {
	p, ok := rbac.PrincipalFromContext(ctx)
	if !ok {
		return nil, auth.Unauthenticated()
	}
	if p.MustChangePassword {
		return nil, Error(403, "SF_PASSWORD_CHANGE_REQUIRED", "Password change required")
	}
	if permission != "" && !p.Permissions.Has(permission) {
		return nil, auth.Forbidden()
	}
	return p, nil
}
func Lookup(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return auth.NotFound()
	}
	return auth.SafeError(err)
}
func JSON(value any) string { b, _ := json.Marshal(value); return string(b) }
func Audit(ctx context.Context, tx *gorm.DB, p *rbac.Principal, action, kind string, id int64, result string, detail map[string]any) error {
	info := auth.RequestInfoFromContext(ctx)
	event := audit.Event{ActorKind: "system", Action: action, ResourceKind: kind, ResourceID: strconv.FormatInt(id, 10), Result: result, Detail: detail, IP: info.IP, RequestID: info.RequestID}
	if p != nil {
		event.ActorKind = p.Kind
		event.ActorID = p.UserID
		event.ActorName = p.Username
	}
	return audit.New(tx).RecordTx(ctx, tx, event)
}

type Page[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

func Paginate[T any](items []T, page, size int) (Page[T], error) {
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 20
	}
	if page < 1 || page > 1000000 || size < 1 || size > 200 {
		return Page[T]{}, auth.Invalid("Page must be 1–1000000 and pageSize must be 1–200")
	}
	start := min((page-1)*size, len(items))
	end := min(start+size, len(items))
	return Page[T]{Items: items[start:end], Total: len(items), Page: page, PageSize: size}, nil
}
