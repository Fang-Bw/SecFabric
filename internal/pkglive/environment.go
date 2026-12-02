package pkglive

import (
	"bufio"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/JimWen/secfabric/internal/executor"
)

// ReadEnvironment never executes shell syntax or expands environment references.
// Only SF_CONFIG_* and SF_SECRET_* keys are accepted; errors omit file contents.
func ReadEnvironment(path string) (executor.Device, error) {
	d := executor.Device{Config: map[string]any{}, Secret: map[string]any{}}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return d, errors.New("live env file must be a private regular file (0600)")
	}
	f, err := os.Open(path)
	if err != nil {
		return d, errors.New("cannot open live env file")
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return d, errors.New("invalid live env assignment")
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '\'' || value[0] == '"') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		target := d.Config
		prefix := "SF_CONFIG_"
		if strings.HasPrefix(key, "SF_SECRET_") {
			target = d.Secret
			prefix = "SF_SECRET_"
		}
		if !strings.HasPrefix(key, prefix) {
			return d, errors.New("unsupported live env key")
		}
		name := strings.ToLower(strings.TrimPrefix(key, prefix))
		if _, ok := target[name]; ok {
			return d, errors.New("duplicate live env key")
		}
		var v any = value
		if prefix == "SF_CONFIG_" && (value == "true" || value == "false") {
			v = value == "true"
		}
		target[name] = v
	}
	if s.Err() != nil {
		return d, errors.New("cannot read live env file")
	}
	base, _ := d.Config["base_url"].(string)
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return d, errors.New("invalid live device origin")
	}
	ip := net.ParseIP(u.Hostname())
	local := strings.EqualFold(u.Hostname(), "localhost") || (ip != nil && ip.IsLoopback())
	if local && (u.Port() == "8080" || u.Port() == "8081" || u.Port() == "8082" || u.Port() == "8083") {
		return d, errors.New("live device origin is reserved")
	}
	return d, nil
}
