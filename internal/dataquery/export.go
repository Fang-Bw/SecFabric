package dataquery

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/metastore"
	"github.com/JimWen/secfabric/internal/rbac"
	"gorm.io/gorm"
)

type Export struct {
	Body                  []byte
	ContentType, Filename string
	Rows                  int
	Truncated             bool
	Basis                 Basis
}

func (s *Service) Export(ctx context.Context, id, format string, columns []string) (Export, error) {
	c, err := s.get(ctx, id)
	if err != nil {
		return Export{}, err
	}
	out, err := exportRows(c, format, columns, s.options.MaxExportRows)
	if err != nil {
		return Export{}, err
	}
	err = s.auth.WithActor(ctx, rbac.DataSearch, false, func(tx *gorm.DB, p *rbac.Principal) error {
		return metastore.Audit(ctx, tx, p, "data.export", "data", 0, "success", map[string]any{"kind": c.Kind.Key, "rows": out.Rows, "format": format, "truncated": out.Truncated})
	})
	return out, err
}
func exportRows(s *session, format string, columns []string, limit int) (Export, error) {
	out := Export{Basis: s.Basis}
	if format != "csv" && format != "json" {
		return out, auth.Invalid("Export format must be csv or json")
	}
	if len(columns) == 0 {
		columns = s.Kind.Columns(s.Request.DataTypes...)
	}
	seen := map[string]bool{}
	for _, key := range columns {
		if _, ok := s.Kind.FieldMap()[key]; !ok || seen[key] {
			return out, auth.Invalid("Invalid export column")
		}
		seen[key] = true
	}
	rows := s.Rows[:min(max(limit, 0), len(s.Rows))]
	out.Rows = len(rows)
	out.Truncated = s.Basis.Truncated || len(rows) < len(s.Rows)
	out.Filename = "secfabric-" + s.Kind.Key + "-" + time.Now().UTC().Format("20060102T150405Z") + "." + format
	if format == "json" {
		items := []map[string]any{}
		for _, row := range rows {
			v := map[string]any{}
			for _, key := range columns {
				v[key] = row[key]
			}
			items = append(items, v)
		}
		out.Body, _ = json.Marshal(map[string]any{"rows": items, "basis": s.Basis, "exportTruncated": out.Truncated})
		out.ContentType = "application/json"
		return out, nil
	}
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	if err := w.Write(columns); err != nil {
		return out, err
	}
	for _, row := range rows {
		values := make([]string, len(columns))
		for i, key := range columns {
			values[i] = csvValue(row[key])
		}
		if err := w.Write(values); err != nil {
			return out, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return out, err
	}
	out.Body = b.Bytes()
	out.ContentType = "text/csv; charset=utf-8"
	return out, nil
}
func csvValue(v any) string {
	if v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		b, err := json.Marshal(v)
		if err == nil {
			s = string(b)
		} else {
			s = fmt.Sprint(v)
		}
	}
	trimmed := strings.TrimLeft(s, " \t\r\n")
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + s
	}
	return s
}
