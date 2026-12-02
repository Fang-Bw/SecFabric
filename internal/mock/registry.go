// Package mock hosts the package-catalog keyed simulator registry.
package mock

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/mock/protocol"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type Definition struct {
	Demo         *DemoDeviceSpec `json:"-"`
	ID           string          `json:"id"`
	Auth         []string        `json:"auth"`
	Pagination   []string        `json:"pagination"`
	Capabilities []string        `json:"capabilities"`
	Datasets     []string        `json:"datasets"`
	Faults       []string        `json:"faults"`
}

// DemoDeviceSpec opts a registered mock into demo --vendors. Constructors receive
// the selected package (including variants), a loopback address and a fresh secret.
// Probe declares whether the package has a usable read-only connectivity probe.
// Runtime builders and credentials are never included in mock CLI metadata.
type DemoDeviceSpec struct {
	Name        func(*pkgspec.Package) string
	Credentials func(pkg *pkgspec.Package, address, credential string) (config, secrets map[string]any)
	Labels      map[string]string
	Probe       bool
}
type Options struct {
	Seed       int64
	Credential string
	Fault      string
}

var faultModes = []string{"none", "error", "rate-limit", "delay", "disconnect"}

// List returns caller-owned metadata used by both the CLI and generated docs.
func List() []Definition {
	definitions := []Definition{}
	for _, entry := range entries {
		d := entry.Definition
		d.Auth = slices.Clone(d.Auth)
		d.Pagination = slices.Clone(d.Pagination)
		d.Capabilities = slices.Clone(d.Capabilities)
		d.Datasets = slices.Clone(d.Datasets)
		d.Faults = slices.Clone(faultModes)
		d.Demo = cloneDemo(d.Demo)
		definitions = append(definitions, d)
	}
	slices.SortFunc(definitions, func(a, b Definition) int { return strings.Compare(a.ID, b.ID) })
	return definitions
}

// Server contains one simulator and a thread-safe, reversible fault switch.
type Server struct {
	handler http.Handler
	mu      sync.RWMutex
	fault   string
}

func New(id string, options Options) (*Server, error) {
	if options.Credential == "" {
		return nil, fmt.Errorf("mock credential must not be empty")
	}
	canonical := id
	if !strings.Contains(id, "/") {
		canonical = "demo/demo-" + strings.TrimPrefix(id, "demo-")
	}
	for _, entry := range entries {
		if entry.ID != canonical {
			continue
		}
		server := &Server{}
		if err := server.SetFault(options.Fault); err != nil {
			return nil, err
		}
		server.handler = entry.build(options)
		return server, nil
	}
	return nil, fmt.Errorf("unknown mock %q", id)
}

func (s *Server) SetFault(mode string) error {
	if mode == "" {
		mode = "none"
	}
	if !slices.Contains(faultModes, mode) {
		return fmt.Errorf("unknown mock fault %q", mode)
	}
	s.mu.Lock()
	s.fault = mode
	s.mu.Unlock()
	return nil
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	mode := s.fault
	s.mu.RUnlock()
	switch mode {
	case "error":
		protocol.Error(w, 503, "temporarily unavailable")
		return
	case "rate-limit":
		w.Header().Set("Retry-After", "1")
		protocol.Error(w, 429, "rate limited")
		return
	case "disconnect":
		panic(http.ErrAbortHandler)
	case "delay":
		timer := time.NewTimer(2 * time.Second)
		defer timer.Stop()
		select {
		case <-r.Context().Done():
			return
		case <-timer.C:
		}
	}
	s.handler.ServeHTTP(w, r)
}

type registration struct {
	Definition
	build func(Options) http.Handler
}

// Register adds a package simulator from a batch's init function. Registration
// finishes before serving starts; duplicate identities are programming errors.
func Register(definition Definition, build func(Options) http.Handler) {
	if !registrationID.MatchString(definition.ID) || build == nil {
		panic("invalid mock registration")
	}
	if definition.Demo != nil && (definition.Demo.Name == nil || definition.Demo.Credentials == nil) {
		panic("demo registration requires name and credential constructors")
	}
	for _, entry := range entries {
		if entry.ID == definition.ID {
			panic("duplicate mock registration: " + definition.ID)
		}
	}
	definition.Demo = cloneDemo(definition.Demo)
	entries = append(entries, registration{Definition: definition, build: build})
}

func cloneDemo(spec *DemoDeviceSpec) *DemoDeviceSpec {
	if spec == nil {
		return nil
	}
	copy := *spec
	copy.Labels = make(map[string]string, len(spec.Labels))
	for key, value := range spec.Labels {
		copy.Labels[key] = value
	}
	return &copy
}

var registrationID = regexp.MustCompile(`^[a-z][a-z0-9-]*/[a-z][a-z0-9-]*$`)
var entries []registration
