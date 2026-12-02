package dataquery

import (
	"context"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
)

type Parsed struct {
	Filter        filter.Node          `json:"filter"`
	Q             string               `json:"q"`
	Representable bool                 `json:"representable"`
	Diagnostics   []*filter.Diagnostic `json:"diagnostics"`
}

func (s *Service) Parse(ctx context.Context, kind string, q *string, n filter.Node) (Parsed, error) {
	out := Parsed{Diagnostics: []*filter.Diagnostic{}}
	kinds, err := s.Kinds(ctx)
	if err != nil {
		return out, err
	}
	for _, k := range kinds {
		if k.Key != kind || k.Reserved {
			continue
		}
		if q != nil {
			if !n.Empty() {
				return out, auth.Invalid("Provide q or filter, not both")
			}
			n, err = filter.Parse(*q, k.FieldMap())
		} else {
			err = filter.Validate(n, k.FieldMap())
		}
		if err != nil {
			d, ok := err.(*filter.Diagnostic)
			if !ok {
				d = &filter.Diagnostic{Position: 0, Message: err.Error()}
			}
			out.Diagnostics = append(out.Diagnostics, d)
			return out, nil
		}
		out.Filter = n
		out.Q, out.Representable = filter.Text(n, k.FieldMap())
		return out, nil
	}
	return out, auth.Invalid("Unknown data kind")
}
