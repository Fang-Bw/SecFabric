package dispatch

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
	"github.com/JimWen/secfabric/internal/query"
)

var interpolation = regexp.MustCompile(`\$\{([a-z][a-z0-9_.]*)\}`)

// Ownership fields are taken only from asset.lookup, never from caller data.
var assetFields = map[string]string{
	"ci_id": "STRING", "ci_class": "STRING", "name": "STRING", "ips": "ARRAY",
	"owner": "STRING", "owner_group": "STRING", "department": "STRING",
	"business_name": "STRING", "environment": "STRING", "criticality": "STRING",
	"contacts": "ARRAY", "source_device_id": "NUMBER",
}

func ruleFields(kind string) map[string]datakind.Field {
	k, _ := datakind.Lookup(kind)
	fields := k.FieldMap()
	delete(fields, "raw")
	for key, typ := range assetFields {
		fields["asset."+key] = datakind.Field{Key: "asset." + key, Type: typ}
	}
	return fields
}
func hasSelector(s query.Selector) bool { return len(s.DeviceIDs) > 0 || len(s.Labels) > 0 }
func ValidateRule(r Rule) error {
	k, ok := datakind.Lookup(r.Kind)
	if !ok || k.Reserved {
		return auth.Invalid("A supported data kind is required")
	}
	if strings.TrimSpace(r.Name) == "" || len(r.Name) > 200 || r.Order < 0 {
		return auth.Invalid("Invalid dispatch rule name or order")
	}
	if r.Type != "event" && r.Type != "change_approval" {
		return auth.Invalid("Invalid dispatch rule type")
	}
	if !hasSelector(r.Target) {
		return auth.Invalid("An explicit ITSM device or label selector is required")
	}
	if !slices.Contains([]string{"incident", "service_request", "change", "problem", "task"}, r.TicketType) {
		return auth.Invalid("Invalid ticket type")
	}
	if r.Type == "change_approval" && r.TicketType != "change" {
		return auth.Invalid("Approval rules require change tickets")
	}
	if r.Type == "change_approval" && r.Kind != "event" {
		return auth.Invalid("Approval rules require the event data kind")
	}
	if r.WindowSeconds < 1 || r.WindowSeconds > 31536000 || r.WindowLimit < 1 || r.WindowLimit > 10000 || r.SuppressionSeconds < 0 || r.SuppressionSeconds > 31536000 {
		return auth.Invalid("Invalid dispatch window or limit")
	}
	fields := ruleFields(r.Kind)
	if err := filter.Validate(r.Filter, fields); err != nil {
		return auth.Invalid("Invalid dispatch filter: " + err.Error())
	}
	if err := validateTemplates(r, fields); err != nil {
		return err
	}
	return validatePriority(r.Template, fields)
}
func validateTemplates(r Rule, fields map[string]datakind.Field) error {
	if strings.TrimSpace(r.Template.Title) == "" || strings.TrimSpace(r.Template.Description) == "" || strings.TrimSpace(r.DedupKeyTemplate) == "" {
		return auth.Invalid("Title, description and deduplication template are required")
	}
	for _, value := range []string{r.Template.Title, r.Template.Description, r.DedupKeyTemplate, r.Template.AssignmentGroup, r.Template.Category, r.Template.Assignee} {
		if len(value) > 16384 {
			return auth.Invalid("Dispatch template is too long")
		}
		for _, token := range interpolation.FindAllStringSubmatch(value, -1) {
			field, ok := fields[token[1]]
			if !ok || field.Type == "JSON" {
				return auth.Invalid("Dispatch template references an unsupported field")
			}
		}
		if strings.Contains(interpolation.ReplaceAllString(value, ""), "${") {
			return auth.Invalid("Only field interpolation is supported")
		}
	}
	return nil
}
func validatePriority(t Template, fields map[string]datakind.Field) error {
	if t.Priority != "" && !validPriority(t.Priority) {
		return auth.Invalid("Priority must be p1, p2, p3 or p4")
	}
	if t.PriorityField != "" {
		if _, ok := fields[t.PriorityField]; !ok {
			return auth.Invalid("Unknown priority mapping field")
		}
	}
	for _, p := range t.PriorityMap {
		if !validPriority(p) {
			return auth.Invalid("Priority mapping must use p1, p2, p3 or p4")
		}
	}
	return nil
}
func validPriority(v string) bool { return slices.Contains([]string{"p1", "p2", "p3", "p4"}, v) }
func normalizeEvent(req Request) (map[string]any, error) {
	k, ok := datakind.Lookup(req.Kind)
	if !ok || k.Reserved {
		return nil, auth.Invalid("A supported event kind is required")
	}
	raw, err := json.Marshal(req.Event)
	if err != nil || len(raw) > 256*1024 {
		return nil, auth.Invalid("Event must be JSON and at most 256 KiB")
	}
	row := map[string]any{"kind": req.Kind}
	for _, field := range k.Fields {
		value, exists := req.Event[field.Key]
		if !exists || value == nil || field.Key == "raw" || field.Type == "JSON" || field.Key == "kind" {
			continue
		}
		if !datakind.ValidValue(field.Type, value) {
			return nil, auth.Invalid("Invalid standard event field: " + field.Key)
		}
		row[field.Key] = canonicalValue(field.Type, value)
	}
	return row, nil
}
func interpolate(value string, row map[string]any) string {
	return interpolation.ReplaceAllStringFunc(value, func(token string) string {
		v, ok := row[token[2:len(token)-1]]
		if !ok || v == nil {
			return ""
		}
		if values, ok := v.([]any); ok {
			data, _ := json.Marshal(values)
			return string(data)
		}
		return fmt.Sprint(v)
	})
}
func renderTicket(r Rule, row map[string]any) (map[string]any, string, error) {
	priority := r.Template.Priority
	if priority == "" {
		priority = "p3"
	}
	if mapped, ok := r.Template.PriorityMap[fmt.Sprint(row[r.Template.PriorityField])]; ok {
		priority = mapped
	}
	ticket := map[string]any{"title": interpolate(r.Template.Title, row), "description": interpolate(r.Template.Description, row), "priority": priority, "type": r.TicketType}
	for name, value := range map[string]string{"assignment_group": r.Template.AssignmentGroup, "category": r.Template.Category, "assignee": r.Template.Assignee} {
		if rendered := interpolate(value, row); rendered != "" {
			ticket[name] = rendered
		}
	}
	key := strings.TrimSpace(interpolate(r.DedupKeyTemplate, row))
	if key == "" || len(key) > 512 {
		return nil, "", auth.Invalid("Rendered deduplication key is empty or too long")
	}
	if strings.TrimSpace(ticket["title"].(string)) == "" || utf8.RuneCountInString(ticket["title"].(string)) > 500 || len(ticket["description"].(string)) > 65536 {
		return nil, "", auth.Invalid("Rendered ticket is empty or too long")
	}
	return ticket, key, nil
}

func canonicalValue(typ string, value any) any {
	switch typ {
	case "IP":
		ip, _ := netip.ParseAddr(value.(string))
		return ip.Unmap().String()
	case "TIME":
		timestamp, _ := datakind.Time(value)
		return timestamp.UTC().Format(time.RFC3339Nano)
	default:
		return value
	}
}
