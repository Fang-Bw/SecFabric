package logic

import (
	"encoding/json"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/dataquery"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
)

func dataRequest(v any) (dataquery.Request, error) {
	var out dataquery.Request
	b, err := json.Marshal(v)
	if err == nil {
		err = json.Unmarshal(b, &out)
	}
	if err != nil {
		return out, auth.Invalid("Invalid data search request")
	}
	return out, nil
}
func dataFilter(v any) (filter.Node, error) {
	var out filter.Node
	if v == nil {
		return out, nil
	}
	b, err := json.Marshal(v)
	if err == nil {
		err = json.Unmarshal(b, &out)
	}
	if err != nil {
		return out, auth.Invalid("Invalid FilterSpec")
	}
	return out, nil
}
func dataSort(v string) ([]dataquery.Sort, error) {
	var out []dataquery.Sort
	if v == "" {
		return out, nil
	}
	if json.Unmarshal([]byte(v), &out) != nil {
		return nil, auth.Invalid("sort must be a JSON array")
	}
	return out, nil
}
