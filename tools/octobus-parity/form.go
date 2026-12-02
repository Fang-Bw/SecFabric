package main

import (
	"mime"
	"net/url"
)

// Transform only a comparison copy. Raw evidence and signature input stay intact.
func normalizeFormRequests(root any) {
	obj, _ := root.(map[string]any)
	requests, _ := obj["requests"].([]any)
	for _, value := range requests {
		r, _ := value.(map[string]any)
		headers, _ := r["headers"].(map[string]any)
		types, _ := headers["content-type"].([]any)
		body, ok := r["body"].(string)
		if !ok || len(types) != 1 {
			continue
		}
		contentType, _ := types[0].(string)
		if !isFormContentType(contentType) {
			continue
		}
		values, err := url.ParseQuery(body)
		if err == nil {
			r["body"] = values
		}
	}
}

func isFormContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "application/x-www-form-urlencoded"
}
