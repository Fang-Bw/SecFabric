package executor

import (
	"context"
	"encoding/json"
	"net/url"
	"unicode/utf8"

	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

func (e *Executor) encodeBody(ctx context.Context, stage expr.Stage, request pkgspec.Request, vars map[string]any) ([]byte, string, error) {
	contentType, ok := map[string]string{"": "application/json", "json": "application/json", "form": "application/x-www-form-urlencoded", "xml": "application/xml", "text": "text/plain; charset=utf-8"}[request.Encoding]
	if !ok {
		return nil, "", failure("SF_UPSTREAM_PROTOCOL", "unsupported request encoding", nil)
	}
	if request.Body == nil {
		return nil, contentType, nil
	}
	var body any
	var err error
	if request.Encoding == "xml" {
		body, err = e.xmlBody(ctx, stage, request.Body, vars)
	} else {
		body, err = e.value(ctx, stage, request.Body, vars, false)
	}
	if err != nil {
		return nil, "", err
	}
	if body == nil {
		return nil, contentType, nil
	}
	data, err := encodeBodyValue(request.Encoding, body)
	return data, contentType, err
}

func (e *Executor) xmlBody(ctx context.Context, stage expr.Stage, body any, vars map[string]any) (any, error) {
	compiled, err := e.expr.XMLValue(stage, body)
	if err != nil {
		return nil, failure("SF_EXPR_EVAL", "XML body must be a string template", nil)
	}
	return compiled.Eval(ctx, vars)
}

func encodeBodyValue(encoding string, body any) ([]byte, error) {
	switch encoding {
	case "", "json":
		data, err := expr.CompactJSON(body)
		if err != nil {
			return nil, failure("SF_EXPR_EVAL", "body is not a JSON value", nil)
		}
		return data, nil
	case "form":
		return encodeForm(body)
	default:
		text, ok := body.(string)
		if !ok || !utf8.ValidString(text) {
			return nil, failure("SF_EXPR_EVAL", "text body must be a UTF-8 string", nil)
		}
		return []byte(text), nil
	}
}

func encodeForm(body any) ([]byte, error) {
	object, ok := body.(map[string]any)
	if !ok {
		return nil, failure("SF_EXPR_EVAL", "form body must be an object", nil)
	}
	values := url.Values{}
	for key, value := range object {
		if !utf8.ValidString(key) {
			return nil, failure("SF_EXPR_EVAL", "form keys must be UTF-8 strings", nil)
		}
		if err := addFormValue(values, key, value); err != nil {
			return nil, err
		}
	}
	return []byte(values.Encode()), nil
}

func addFormValue(values url.Values, key string, value any) error {
	list, ok := value.([]any)
	if !ok {
		list = []any{value}
	}
	for _, item := range list {
		if item == nil {
			continue
		}
		text, err := formScalar(item)
		if err != nil {
			return err
		}
		values.Add(key, text)
	}
	return nil
}

func formScalar(value any) (string, error) {
	switch value := value.(type) {
	case string:
		if utf8.ValidString(value) {
			return value, nil
		}
	case bool, int, int64, uint64, float64, json.Number:
		data, err := expr.CompactJSON(value)
		if err == nil {
			return string(data), nil
		}
	}
	return "", failure("SF_EXPR_EVAL", "form values must be UTF-8 scalars; nested objects and arrays are unsupported", nil)
}
