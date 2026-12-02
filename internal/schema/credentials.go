package schema

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// LocalReference resolves a local JSON pointer, including escaped names and
// array positions. Anchor/remote references cannot define credential fields.
func LocalReference(root map[string]any, ref string) map[string]any {
	decoded, err := url.PathUnescape(strings.TrimPrefix(ref, "#"))
	if err != nil || !strings.HasPrefix(ref, "#/") {
		return nil
	}
	var node any = root
	for _, part := range strings.Split(strings.TrimPrefix(decoded, "/"), "/") {
		key := strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		node = referenceChild(node, key)
	}
	value, _ := node.(map[string]any)
	return value
}

func referenceChild(node any, key string) any {
	switch value := node.(type) {
	case map[string]any:
		return value[key]
	case []any:
		i, err := strconv.Atoi(key)
		if err != nil || i < 0 || i >= len(value) {
			return nil
		}
		return value[i]
	default:
		return nil
	}
}

// CredentialPaths checks the write-only API's representable secret boundary:
// named object properties, local references and combinators. A secret hidden
// beneath a dynamic/conditional/array schema must not be treated as public.
func CredentialPaths(root map[string]any) error {
	return credentialPaths(root, root, true, false, 0)
}
func credentialPaths(node, root map[string]any, representable, field bool, depth int) error {
	if depth > 32 {
		return errors.New("credential schema references must be acyclic and at most 32 levels deep")
	}
	if node["x-sf-secret"] == true && (!representable || !field) {
		return errors.New("secret annotations require named object properties; dynamic, conditional and array secret locations are unsupported")
	}
	for key, value := range node {
		if err := credentialKeyword(key, value, root, representable, field, depth); err != nil {
			return err
		}
	}
	return nil
}
func credentialKeyword(key string, value any, root map[string]any, representable, field bool, depth int) error {
	switch key {
	case "$defs", "definitions", "default", "enum", "const", "examples":
		return nil
	case "$dynamicRef", "$recursiveRef", "$id", "$anchor", "$dynamicAnchor":
		return errors.New("credential references must use local JSON pointers through $ref")
	case "$ref":
		ref, _ := value.(string)
		target := LocalReference(root, ref)
		if target == nil {
			return errors.New("credential references must use local JSON pointers")
		}
		return credentialPaths(target, root, representable, field, depth+1)
	case "properties":
		return credentialPropertyPaths(value, root, representable, depth+1)
	case "allOf", "anyOf", "oneOf":
		branches, _ := value.([]any)
		return credentialBranchPaths(branches, root, representable, field, depth+1)
	default:
		return unsupportedCredentialChildren(value, root, depth+1)
	}
}
func credentialPropertyPaths(value any, root map[string]any, representable bool, depth int) error {
	fields, _ := value.(map[string]any)
	for _, child := range fields {
		spec, _ := child.(map[string]any)
		if err := credentialPaths(spec, root, representable, true, depth); err != nil {
			return err
		}
	}
	return nil
}
func credentialBranchPaths(branches []any, root map[string]any, representable, field bool, depth int) error {
	for _, child := range branches {
		spec, _ := child.(map[string]any)
		if err := credentialPaths(spec, root, representable, field, depth); err != nil {
			return err
		}
	}
	return nil
}
func unsupportedCredentialChildren(value any, root map[string]any, depth int) error {
	switch child := value.(type) {
	case map[string]any:
		return credentialPaths(child, root, false, false, depth)
	case []any:
		return credentialBranchPaths(child, root, false, false, depth+1)
	}
	return nil
}
