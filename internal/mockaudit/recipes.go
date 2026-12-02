package mockaudit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/mock"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

// ReadInput contains only authored inputs. Fixture responses and expected results
// are deliberately unavailable to callers measuring the REST product path.
type ReadInput struct {
	Sample string          `json:"sample"`
	Input  map[string]any  `json:"input,omitempty"`
	Filter filter.Node     `json:"filter"`
	Time   filter.TimeSpec `json:"time"`
}

// ReadRecipe shares the R16 sample selection and clock windows with REST checks.
func ReadRecipe(p *pkgspec.Package, kind, id string, observed time.Time) (ReadInput, error) {
	if kind != "dataset" && kind != "readonly" {
		return ReadInput{}, fmt.Errorf("read recipe requires a dataset or readonly capability")
	}
	c := sample(p, Check{Kind: kind, ID: id})
	tr, err := queryWindow(p, c, observed)
	if err != nil {
		return ReadInput{}, err
	}
	if kind == "dataset" && c.Time.Earliest == "" && !strings.HasPrefix(p.Catalog.Mock, "demo/") {
		anchor := auditTime
		if c.Now != "" {
			if parsed, e := time.Parse(time.RFC3339, c.Now); e == nil {
				anchor = parsed
			}
		}
		tr = filter.TimeRange{From: anchor.Add(-48 * time.Hour), To: anchor.Add(48 * time.Hour)}
	}
	r := ReadInput{Sample: c.Name, Input: c.Input, Time: filter.TimeSpec{Earliest: tr.From.Format(time.RFC3339), Latest: tr.To.Format(time.RFC3339)}}
	if kind != "dataset" {
		return r, nil
	}
	d, ok := p.Dataset(id)
	if !ok {
		return r, fmt.Errorf("unknown dataset %s", id)
	}
	if liveEventClock(p, d) {
		tr = filter.TimeRange{From: observed.UTC().Add(-time.Hour), To: observed.UTC().Add(time.Hour)}
		r.Time = filter.TimeSpec{Earliest: tr.From.Format(time.RFC3339), Latest: tr.To.Format(time.RFC3339)}
	}
	plan, err := d.Plan(context.Background(), filter.Node{}, tr, false)
	if err != nil {
		return r, err
	}
	op, _ := p.Operation(d.Operation)
	required, _ := op.Input["required"].([]any)
	props, _ := op.Input["properties"].(map[string]any)
	for _, key := range required {
		name, _ := key.(string)
		prop, _ := props[name].(map[string]any)
		if plan.Input[name] == nil && prop["default"] == nil {
			r.Filter = requiredFilter(p, d, c)
		}
	}
	return r, nil
}

// Credential is an explicitly fake value accepted only by locally owned mocks.
func Credential() string { return credential }

// ReadCredentials uses the Demo specification when present. Older built-in and
// session-only mocks retain the same synthetic bootstrap recipe as R16.
func ReadCredentials(p *pkgspec.Package, d mock.Definition, address string) (map[string]any, map[string]any, error) {
	c := sample(p, Check{Kind: "probe", ID: p.Probe.Operation})
	if d.Demo != nil {
		c = pkgspec.TestCase{}
	}
	config, secrets, err := credentials(p, d, c, address, false)
	if err != nil {
		return nil, nil, err
	}
	properties, _ := p.Connector.Credentials["properties"].(map[string]any)
	for key := range config {
		if _, ok := properties[key]; !ok {
			delete(config, key)
		}
	}
	return config, secrets, nil
}

func requiredFilter(p *pkgspec.Package, d pkgspec.Dataset, c pkgspec.TestCase) filter.Node {
	for _, candidate := range p.Cases {
		if candidate.Dataset == d.ID && candidate.Expect.Success && !candidate.Filter.Empty() {
			return candidate.Filter
		}
	}
	nodes := []filter.Node{}
	for field, push := range d.Pushdown {
		for name, expression := range push.Input {
			if expression == "${q.value}" && c.Input[name] != nil {
				nodes = append(nodes, filter.Node{Field: field, Op: "eq", Value: c.Input[name]})
			}
		}
	}
	if len(nodes) == 1 {
		return nodes[0]
	}
	if len(nodes) > 1 {
		return filter.Node{Logic: "and", Children: nodes}
	}
	return c.Filter
}

// These registered mocks stamp their records with wall-clock time; event maps
// using now likewise represent the current observation, not golden fixture time.
func liveEventClock(p *pkgspec.Package, d pkgspec.Dataset) bool {
	if d.Map[d.Time.Field] == "now" {
		return true
	}
	id := p.Catalog.Mock
	return id == "ndr/qianxin-skyeye-v4-0-14-0-sp2" || id == "ndr/sangfor-xdr-v2-2" || id == "edr/sangfor-edr" || strings.HasPrefix(id, "hids/qingteng-") || id == "waf/chaitin-safeline-v1-0-0"
}
