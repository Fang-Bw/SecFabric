package secret

import (
	"errors"
	"os"
	"regexp"
	"strings"
)

const DefaultEnvPrefix = "SF_DEVICE_SECRET_"

var (
	envName            = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	ErrReferenceDenied = errors.New("SF_SECRET_REF_DENIED: credential references must use the configured device-secret prefix; platform secrets are forbidden")
	ErrUnresolved      = errors.New("SF_SECRET_UNRESOLVED: credential environment reference is unavailable")
)

// EnvPolicy is immutable. Its zero value uses the default device-only namespace.
// A custom prefix is accepted only through validated administrator configuration.
type EnvPolicy struct{ prefix string }

func NewEnvPolicy(prefix string) (EnvPolicy, error) {
	if len(prefix) < 8 || !envName.MatchString(prefix) {
		return EnvPolicy{}, errors.New("Security.SecretEnvPrefix must be a nonempty environment-variable prefix of at least 8 ASCII identifier characters")
	}
	return EnvPolicy{prefix: prefix}, nil
}

func (p EnvPolicy) allowed(name string) bool {
	prefix := p.prefix
	if prefix == "" {
		prefix = DefaultEnvPrefix
	}
	if strings.HasPrefix(name, "SF_MASTER_KEY") || name == "SF_EGRESS_PROXY" || name == "SF_META_DSN" || name == "SF_BOOTSTRAP_ADMIN_PASSWORD" {
		return false
	}
	return envName.MatchString(name) && strings.HasPrefix(name, prefix)
}

// Validate checks references without looking up values or disclosing existence.
// Null updates are allowed here; the credential schema handles field semantics.
func (p EnvPolicy) Validate(source map[string]any) error {
	for _, value := range source {
		if err := p.validateValue(value); err != nil {
			return err
		}
	}
	return nil
}
func (p EnvPolicy) validateValue(value any) error {
	switch v := value.(type) {
	case map[string]any:
		return p.Validate(v)
	case string:
		if strings.HasPrefix(v, "env:") && !p.allowed(strings.TrimPrefix(v, "env:")) {
			return ErrReferenceDenied
		}
	}
	return nil
}

func Resolve(source map[string]any) (map[string]any, error) { return (EnvPolicy{}).Resolve(source) }

func (p EnvPolicy) Resolve(source map[string]any) (map[string]any, error) {
	if err := p.Validate(source); err != nil {
		return nil, err
	}
	result := map[string]any{}
	for name, value := range source {
		resolved, err := p.resolve(value)
		if err != nil {
			return nil, err
		}
		result[name] = resolved
	}
	return result, nil
}
func (p EnvPolicy) resolve(value any) (any, error) {
	switch v := value.(type) {
	case map[string]any:
		return p.Resolve(v)
	case string:
		if !strings.HasPrefix(v, "env:") {
			return v, nil
		}
		text, ok := os.LookupEnv(strings.TrimPrefix(v, "env:"))
		if !ok || text == "" {
			return nil, ErrUnresolved
		}
		return text, nil
	default:
		return nil, errors.New("credential values must be strings or objects")
	}
}
