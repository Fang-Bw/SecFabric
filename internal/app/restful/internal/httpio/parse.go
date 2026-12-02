package httpio

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/rbac"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

const MaxBodyBytes int64 = 64 << 10

// Parse only accepts exact DSL-declared keys. Path fields can never be supplied
// by a body or query. Raw selector bytes survive until the strict scope parser.
func Parse(r *http.Request, target any) error {
	value := reflect.ValueOf(target).Elem()
	if err := parseHeaders(r, value); err != nil {
		return err
	}
	if err := parsePath(r, value); err != nil {
		return err
	}
	if err := parseQuery(r, value); err != nil {
		return err
	}
	if r.Method == http.MethodGet {
		return nil
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			return StatusError(413, "SF_REQUEST_TOO_LARGE", "Request body exceeds 64 KiB")
		}
		return auth.Invalid("Invalid request body")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = []byte("{}")
	}
	if err := uniqueJSON(json.NewDecoder(bytes.NewReader(raw)), 0); err != nil {
		return auth.Invalid("Request must contain one JSON object with unique keys")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return auth.Invalid("Request must be a JSON object")
	}
	if err := parseBody(fields, value); err != nil {
		return err
	}
	if e, ok := r.Context().Value(exchangeKey{}).(*exchange); ok {
		e.raw = fields
	}
	return nil
}
func parsePath(r *http.Request, v reflect.Value) error {
	vars := pathvar.Vars(r)
	for i := 0; i < v.NumField(); i++ {
		name := v.Type().Field(i).Tag.Get("path")
		if name == "" {
			continue
		}
		if v.Field(i).Kind() == reflect.String {
			pattern := `^[a-z][a-z0-9_.-]{0,127}$`
			if name == "id" {
				pattern = `^[A-Za-z0-9_-]{1,128}$`
			}
			if !regexp.MustCompile(pattern).MatchString(vars[name]) {
				return auth.Invalid("Invalid operation identifier")
			}
			v.Field(i).SetString(vars[name])
			continue
		}
		n, err := strconv.ParseInt(vars[name], 10, 64)
		if err != nil || n <= 0 {
			return auth.Invalid("Path ID must be a positive integer")
		}
		v.Field(i).SetInt(n)
	}
	return nil
}
func parseQuery(r *http.Request, v reflect.Value) error {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return auth.Invalid("Invalid query parameters")
	}
	allowed := map[string]int{}
	for i := 0; i < v.NumField(); i++ {
		tag := v.Type().Field(i).Tag.Get("form")
		if tag != "" {
			allowed[strings.Split(tag, ",")[0]] = i
		}
	}
	for key, values := range query {
		i, ok := allowed[key]
		if !ok || len(values) != 1 {
			return auth.Invalid("Unknown or repeated query parameter")
		}
		if err := setQuery(v.Field(i), values[0]); err != nil {
			return err
		}
	}
	return nil
}
func setQuery(field reflect.Value, raw string) error {
	if field.Kind() == reflect.String {
		field.SetString(raw)
		return nil
	}
	if field.Kind() == reflect.Pointer && field.Type().Elem().Kind() == reflect.Bool {
		if raw != "true" && raw != "false" {
			return auth.Invalid("Boolean query parameters must be true or false")
		}
		value := reflect.New(field.Type().Elem())
		value.Elem().SetBool(raw == "true")
		field.Set(value)
		return nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 || field.OverflowInt(n) {
		return auth.Invalid("Pagination values must be positive integers")
	}
	field.SetInt(n)
	return nil
}

type bodyField struct {
	value    reflect.Value
	required bool
}

func parseBody(fields map[string]json.RawMessage, v reflect.Value) error {
	allowed := map[string]bodyField{}
	collectBodyFields(v, allowed)
	for name, field := range allowed {
		if _, ok := fields[name]; !ok && field.required {
			return auth.Invalid("Missing required JSON field")
		}
	}
	for name, raw := range fields {
		field, ok := allowed[name]
		if !ok {
			return auth.Invalid("Unknown JSON field")
		}
		if err := decodeField(name, raw, field.value); err != nil {
			return err
		}
	}
	return nil
}

// Anonymous DSL structures share their JSON fields with the outer request.
// Path and header fields have no JSON tag and are never included in this map.
func collectBodyFields(v reflect.Value, allowed map[string]bodyField) {
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		tag := field.Tag.Get("json")
		if field.Anonymous && tag == "" && v.Field(i).Kind() == reflect.Struct {
			collectBodyFields(v.Field(i), allowed)
			continue
		}
		if tag == "" || tag == "-" {
			continue
		}
		allowed[strings.Split(tag, ",")[0]] = bodyField{value: v.Field(i), required: !strings.Contains(tag, ",optional")}
	}
}
func decodeField(name string, raw json.RawMessage, v reflect.Value) error {
	if name == "scope" || name == "selector" && scopeSelector(v.Type()) {
		if _, err := rbac.ParseSelector(string(raw)); err != nil {
			return auth.Invalid("Invalid labels selector")
		}
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) && v.Kind() != reflect.Pointer {
		return auth.Invalid("JSON field cannot be null")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v.Addr().Interface()); err != nil {
		return auth.Invalid("Invalid JSON field type")
	}
	return nil
}
func uniqueJSON(decoder *json.Decoder, depth int) error {
	if depth > 32 {
		return errors.New("JSON nesting too deep")
	}
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, ok := token.(json.Delim)
	if ok {
		if err := uniqueContainer(decoder, delimiter, depth); err != nil {
			return err
		}
	}
	if depth == 0 {
		if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
			return errors.New("trailing JSON")
		}
	}
	return nil
}
func uniqueContainer(decoder *json.Decoder, delimiter json.Delim, depth int) error {
	keys := map[string]bool{}
	for decoder.More() {
		if delimiter == '{' {
			key, err := decoder.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok || keys[name] {
				return errors.New("duplicate JSON key")
			}
			keys[name] = true
		}
		if err := uniqueJSON(decoder, depth+1); err != nil {
			return err
		}
	}
	_, err := decoder.Token()
	return err
}

func scopeSelector(t reflect.Type) bool {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return false
	}
	field, ok := t.FieldByName("Labels")
	return ok && field.Type.Kind() == reflect.Map && field.Type.Elem().Kind() == reflect.Slice
}

// Headers declared by the DSL remain separate from JSON and path fields.
func parseHeaders(r *http.Request, v reflect.Value) error {
	for i := 0; i < v.NumField(); i++ {
		tag := v.Type().Field(i).Tag.Get("header")
		if tag == "" {
			continue
		}
		values := r.Header.Values(strings.Split(tag, ",")[0])
		if len(values) > 1 {
			return auth.Invalid("Repeated request header")
		}
		if len(values) == 1 {
			v.Field(i).SetString(values[0])
		}
	}
	return nil
}
