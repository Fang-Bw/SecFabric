package pkglive

import (
	"bytes"
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestDeviceEvidencePackagesContainNoLiveEnvironmentValues(t *testing.T) {
	root := filepath.Join("..", "..")
	// Missing local credentials never skip the portable address check.
	values := localValues(filepath.Join(root, ".cache", "live", "qingteng.env"))
	for _, name := range []string{"qingteng-hids-v3-4", "qingteng-hids-v5"} {
		err := filepath.WalkDir(filepath.Join(root, "packages", "hids", name), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, value := range values {
				if len(value) > 0 && bytes.Contains(raw, []byte(value)) {
					t.Errorf("local environment value found in %s (value withheld)", path)
				}
			}
			if strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".json") {
				require.NoError(t, checkAddressDocument(raw), "%s", path)
			}
			return nil
		})
		require.NoError(t, err)
	}
}

func TestAddressHygieneDistinguishesVersionFromNetworkAddress(t *testing.T) {
	require.NoError(t, checkAddressDocument([]byte(`{"productVersion":"3.4.1.58","host":"192.0.2.41","sourceRef":"manual@3.4.1.58:/read"}`)))
	for _, raw := range []string{`{"host":"10.23.45.67"}`, `{"host":"3.4.1.58"}`, `{"nested":["https://172.18.2.3/read"]}`} {
		require.Error(t, checkAddressDocument([]byte(raw)))
	}
}

func localValues(path string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	values := []string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		_, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), "\"'")
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}

var dottedAddress = regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`)
var referenceVersion = regexp.MustCompile(`@[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+:`)
var documentationNetworks = []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24")}

func checkAddressDocument(raw []byte) error {
	b, err := yaml.YAMLToJSON(raw)
	if err != nil {
		return err
	}
	var v any
	if err = json.Unmarshal(b, &v); err != nil {
		return err
	}
	return checkAddressValue("", v)
}
func checkAddressValue(key string, v any) error {
	switch value := v.(type) {
	case map[string]any:
		for k, x := range value {
			if err := checkAddressValue(k, x); err != nil {
				return err
			}
		}
	case []any:
		for _, x := range value {
			if err := checkAddressValue(key, x); err != nil {
				return err
			}
		}
	case string:
		if key == "productVersion" || key == "productVersions" || key == "version" {
			return nil
		}
		if key == "sourceRef" {
			value = referenceVersion.ReplaceAllString(value, "@version:")
		}
		for _, candidate := range dottedAddress.FindAllString(value, -1) {
			if !documentedAddress(candidate) {
				return &addressHygieneError{}
			}
		}
	}
	return nil
}

type addressHygieneError struct{}

func (*addressHygieneError) Error() string {
	return "non-documentation network address (value withheld)"
}
func documentedAddress(s string) bool {
	ip, err := netip.ParseAddr(s)
	if err != nil {
		return true
	}
	if ip.IsLoopback() || ip.IsUnspecified() {
		return true
	}
	for _, prefix := range documentationNetworks {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}
