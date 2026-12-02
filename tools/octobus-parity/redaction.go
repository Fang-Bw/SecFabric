package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/JimWen/secfabric/internal/executor"
)

// Comparison sees original observations. Only the final report projection is
// redacted, retaining each difference's path/kind and the verdict.
// Local roots (parity workspace, reference checkout) can surface in reference
// error messages; tracked reports name them by placeholder instead.
func writeReport(path string, report RunReport, cases []Case, roots []localRoot) error {
	value, err := jsonValue(report)
	if err != nil {
		return err
	}
	value = redactSessionObservations(value, cases)
	return writeJSONFile(path, scrubRoots(executor.Redact(value, reportSecrets(cases)), roots))
}

type localRoot struct{ path, placeholder string }

func scrubRoots(value any, roots []localRoot) any {
	switch value := value.(type) {
	case string:
		for _, root := range roots {
			value = strings.ReplaceAll(value, root.path, root.placeholder)
		}
		return value
	case map[string]any:
		for key, child := range value {
			value[key] = scrubRoots(child, roots)
		}
		return value
	case []any:
		for index, child := range value {
			value[index] = scrubRoots(child, roots)
		}
		return value
	}
	return value
}

// localRoots lists each root with and without symlink resolution (macOS /tmp
// resolves to /private/tmp), longest first so nested roots are replaced whole.
func localRoots(placeholders map[string]string) []localRoot {
	roots := []localRoot{}
	for root, placeholder := range placeholders {
		if root == "" {
			continue
		}
		roots = append(roots, localRoot{root, placeholder})
		if resolved, err := filepath.EvalSymlinks(root); err == nil && resolved != root {
			roots = append(roots, localRoot{resolved, placeholder})
		}
	}
	sort.Slice(roots, func(i, j int) bool { return len(roots[i].path) > len(roots[j].path) })
	return roots
}

func reportSecrets(cases []Case) map[string]any {
	values := []any{}
	for _, c := range cases {
		values = append(values, callSecrets(c.Reference.Secret, c.Reference.Config)...)
		values = append(values, callSecrets(c.SFP.Secret, c.SFP.Config)...)
	}
	return map[string]any{"credentials": values}
}

func callSecrets(secrets, config map[string]any) []any {
	values := []any{secrets}
	usernames := []string{}
	collectUsernames(config, &usernames)
	collectUsernames(secrets, &usernames)
	for _, secret := range secretLeaves(secrets) {
		values = append(values, encodedSecret(secret)...)
		for _, username := range usernames {
			values = append(values, encodedSecret(username+":"+secret)...)
		}
	}
	return values
}

func secretLeaves(value any) []string {
	switch value := value.(type) {
	case string:
		if value != "" {
			return []string{value}
		}
	case map[string]any:
		result := []string{}
		for _, child := range value {
			result = append(result, secretLeaves(child)...)
		}
		return result
	case []any:
		result := []string{}
		for _, child := range value {
			result = append(result, secretLeaves(child)...)
		}
		return result
	}
	return nil
}

func collectUsernames(value any, out *[]string) {
	switch value := value.(type) {
	case map[string]any:
		for key, child := range value {
			collectUsernames(child, out)
			if key == "username" || key == "user" {
				appendUsername(child, out)
			}
		}
	case []any:
		for _, child := range value {
			collectUsernames(child, out)
		}
	}
}

func appendUsername(value any, out *[]string) {
	if username, ok := value.(string); ok && username != "" {
		*out = append(*out, username)
	}
}

func encodedSecret(value string) []any {
	escaped, _ := json.Marshal(value)
	values := []any{value, strings.Trim(value, " \t"), url.QueryEscape(value), url.PathEscape(value), strings.ReplaceAll(url.QueryEscape(value), "+", "%20"), string(escaped[1 : len(escaped)-1])}
	for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		values = append(values, encoding.EncodeToString([]byte(value)))
	}
	return values
}

func redactLog(data []byte, cases []Case) []byte {
	value := executor.Redact(string(data), reportSecrets(cases))
	return []byte(executor.Redact(value, sessionSecrets(cases)).(string))
}

func sessionLeaves(value any) []any {
	switch value := value.(type) {
	case map[string]any:
		var result []any
		for _, child := range value {
			result = append(result, sessionLeaves(child)...)
		}
		return result
	case []any:
		var result []any
		for _, child := range value {
			result = append(result, sessionLeaves(child)...)
		}
		return result
	default:
		return []any{value}
	}
}

func sessionSecrets(cases []Case) map[string]any {
	var encoded []any
	for _, c := range cases {
		for _, value := range sessionLeaves(c.session.secrets()) {
			if value != nil {
				encoded = append(encoded, encodedSecret(fmt.Sprint(value))...)
			}
		}
	}
	return map[string]any{"setup": encoded}
}

// Dynamic IDs can coincide with case names, verdicts or verification booleans.
// Restrict this projection to observations and diagnostics, after comparison.
func redactSessionObservations(value any, cases []Case) any {
	report := value.(map[string]any)
	results, _ := report["cases"].([]any)
	var leaves []any
	for _, c := range cases {
		leaves = append(leaves, sessionLeaves(c.session.secrets())...)
	}
	secrets := sessionSecrets(cases)
	for _, item := range results {
		result := item.(map[string]any)
		for _, key := range []string{"reference", "sfp", "differences", "byteDifferences", "error"} {
			if child, ok := result[key]; ok {
				result[key] = executor.Redact(redactSessionScalars(child, leaves), secrets)
			}
		}
	}
	return report
}

func redactSessionScalars(value any, leaves []any) any {
	switch value := value.(type) {
	case map[string]any:
		for key, child := range value {
			value[key] = redactSessionScalars(child, leaves)
		}
		return value
	case []any:
		for index, child := range value {
			value[index] = redactSessionScalars(child, leaves)
		}
		return value
	default:
		for _, leaf := range leaves {
			if value == leaf {
				return "***"
			}
		}
		return value
	}
}

// Buffer output until shutdown so credentials split across writes or lines are
// never persisted in cleartext. Oversized logs are discarded entirely.
type safeLog struct {
	mu               sync.Mutex
	file             *os.File
	buffer           bytes.Buffer
	cases            []Case
	overflow, closed bool
}

func newSafeLog(path string, cases []Case) (*safeLog, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	return &safeLog{file: file, cases: cases}, nil
}

func (log *safeLog) Write(data []byte) (int, error) {
	log.mu.Lock()
	defer log.mu.Unlock()
	if log.closed {
		return 0, os.ErrClosed
	}
	if log.overflow {
		return len(data), nil
	}
	if log.buffer.Len()+len(data) > 8<<20 {
		log.buffer.Reset()
		log.overflow = true
		return len(data), nil
	}
	return log.buffer.Write(data)
}

func (log *safeLog) Close() error {
	log.mu.Lock()
	defer log.mu.Unlock()
	if log.closed {
		return nil
	}
	log.closed = true
	data := log.buffer.Bytes()
	if log.overflow {
		data = []byte("Gateway log discarded: exceeded 8 MiB safety limit.\n")
	}
	_, writeErr := log.file.Write(redactLog(data, log.cases))
	log.buffer.Reset()
	closeErr := log.file.Close()
	if writeErr != nil {
		return fmt.Errorf("write redacted gateway log: %w", writeErr)
	}
	return closeErr
}
