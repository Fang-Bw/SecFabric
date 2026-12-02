package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JimWen/secfabric/internal/egress"
	"github.com/JimWen/secfabric/internal/executor"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

type SetupCall struct {
	Method string         `json:"method"`
	Input  map[string]any `json:"input"`
}

type Call struct {
	EndpointBindings    map[string]string `json:"endpointBindings,omitempty"`
	RuntimeBinRename    *BinRename        `json:"runtimeBinRename,omitempty"`
	EndpointFormat      string            `json:"endpointFormat,omitempty"`
	RuntimeDependencies map[string]string `json:"runtimeDependencies,omitempty"`
	Setup               []SetupCall       `json:"setup,omitempty"`
	Service             string            `json:"service"`
	Method              string            `json:"method"`
	Input               map[string]any    `json:"input"`
	Config              map[string]any    `json:"config"`
	Secret              map[string]any    `json:"secret"`
}
type SFPCall struct {
	Setup     []SFPSetup     `json:"setup,omitempty"`
	Operation string         `json:"operation"`
	Input     map[string]any `json:"input"`
	Config    map[string]any `json:"config"`
	Secret    map[string]any `json:"secret"`
}
type SFPSetup struct {
	Operation string         `json:"operation"`
	Input     map[string]any `json:"input"`
}
type Route struct {
	Headers map[string]string `json:"headers,omitempty"`
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Status  int               `json:"status"`
	Body    any               `json:"body"`
}
type Case struct {
	session              *referenceSession
	encodeInput          referenceInputEncoder
	UpstreamTLS          bool    `json:"upstreamTLS,omitempty"`
	ReferenceUnavailable string  `json:"referenceUnavailable,omitempty"`
	Rules                []Rule  `json:"-"`
	Name                 string  `json:"name"`
	SourceRef            string  `json:"sourceRef"`
	Note                 string  `json:"note,omitempty"`
	Reference            Call    `json:"reference"`
	SFP                  SFPCall `json:"sfp"`
	Upstream             []Route `json:"upstream"`
	Masks                []Mask  `json:"masks"`
}
type RecordedRequest struct {
	RawBody string              `json:"-"`
	Host    string              `json:"-"`
	Method  string              `json:"method"`
	Path    string              `json:"path"`
	Query   map[string][]string `json:"query"`
	Headers map[string][]string `json:"headers"`
	Body    any                 `json:"body"`
}
type Observation struct {
	Requests []RecordedRequest `json:"requests"`
	Output   any               `json:"output"`
}
type CaseResult struct {
	RequestEqual    bool             `json:"requestEqual"`
	SetupOperations []string         `json:"setupOperations,omitempty"`
	SignatureProofs []SignatureProof `json:"signatureProofs,omitempty"`
	Operation       string           `json:"operation"`
	ByteEqual       bool             `json:"byteEqual"`
	SemanticEqual   bool             `json:"semanticEqual"`
	ByteDifferences []Difference     `json:"byteDifferences"`
	AppliedRules    []Rule           `json:"appliedRules"`
	Name            string           `json:"name"`
	Note            string           `json:"note,omitempty"`
	SourceRef       string           `json:"sourceRef"`
	Status          string           `json:"status"`
	Error           string           `json:"error,omitempty"`
	Reference       *Observation     `json:"reference,omitempty"`
	SFP             *Observation     `json:"sfp,omitempty"`
	Differences     []Difference     `json:"differences"`
	Masks           []Mask           `json:"masks"`
}
type ReferenceInvoker func(context.Context, string) (any, error)

func runCase(ctx context.Context, p *pkgspec.Package, c Case, invoke ReferenceInvoker) CaseResult {
	result := CaseResult{Operation: c.SFP.Operation, Name: c.Name, SourceRef: c.SourceRef, Note: c.Note, Status: "error", Differences: []Difference{}, Masks: c.Masks}
	if c.ReferenceUnavailable != "" {
		result.Status, result.Error = "unavailable", c.ReferenceUnavailable
		return result
	}
	recorder := &upstreamRecorder{routes: c.Upstream}
	server := httptest.NewUnstartedServer(recorder)
	if c.UpstreamTLS {
		server.StartTLS()
	} else {
		server.Start()
	}
	defer server.Close()
	output, err := invoke(ctx, server.URL)
	result.Reference = recorder.observe(output)
	if err != nil {
		result.Error = "reference: " + err.Error()
		return result
	}
	policy, err := egress.New(egress.Config{Allowlist: []string{"127.0.0.1/32"}})
	if err != nil {
		result.Error = err.Error()
		return result
	}
	engine := executor.New(executor.Options{Egress: policy})
	defer engine.Close()
	config := copyMap(c.SFP.Config)
	config["base_url"] = server.URL
	device := executor.Device{ID: "parity-case", Config: config, Secret: c.SFP.Secret, PackageRef: p}
	for _, setup := range c.SFP.Setup {
		if _, err := engine.Invoke(ctx, device, setup.Operation, setup.Input); err != nil {
			result.Error = "sfp setup: " + err.Error()
			return result
		}
		result.SetupOperations = append(result.SetupOperations, setup.Operation)
	}
	response, err := engine.Invoke(ctx, device, c.SFP.Operation, c.SFP.Input)
	result.SFP = recorder.observe(response.Data)
	if err != nil {
		result.Error = "sfp: " + err.Error()
		return result
	}
	if len(result.Reference.Requests) == 0 || len(result.SFP.Requests) == 0 {
		result.Error = "both implementations must call the recording upstream"
		return result
	}
	if recorder.failure != "" {
		result.Error = recorder.failure
		return result
	}
	left, err := jsonValue(result.Reference)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	right, err := jsonValue(result.SFP)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.ByteDifferences, err = compare(left, right, nil)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	rules := c.Rules
	if rules == nil {
		rules = defaultRules()
	}
	left, right, result.SignatureProofs, err = recomputeSignatures(ctx, *result.Reference, *result.SFP, signatureSecrets(c), rules)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	semanticRules := []Rule{}
	for _, rule := range rules {
		if rule.Type != "signature-recompute" {
			semanticRules = append(semanticRules, rule)
		}
	}
	compared, err := compareSemantic(left, right, semanticRules, c.Masks)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.ByteEqual, result.SemanticEqual = len(result.ByteDifferences) == 0, compared.SemanticEqual
	for _, rule := range rules {
		if rule.Type == "signature-recompute" && len(result.SignatureProofs) > 0 {
			compared.AppliedRules = append(compared.AppliedRules, rule)
		}
	}
	result.Differences, result.AppliedRules = compared.Differences, compared.AppliedRules
	result.Status = "different"
	if result.SemanticEqual {
		result.Status = "passed"
	}
	result.RequestEqual = requestEquivalent(result)
	return result
}

func jsonValue(value any) (any, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var out any
	err = decodeJSON(bytes.NewReader(b), &out)
	return out, err
}

func decodeJSON(reader io.Reader, target any) error {
	decoder := json.NewDecoder(reader)
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected one complete JSON document")
	}
	return nil
}

func copyMap(source map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range source {
		out[key] = value
	}
	return out
}

type upstreamRecorder struct {
	mu       sync.Mutex
	routes   []Route
	requests []RecordedRequest
	failure  string
}

func (r *upstreamRecorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	recorded, err := recordRequest(req)
	if err != nil {
		r.failure = err.Error()
		http.Error(w, "record request", 500)
		return
	}
	r.requests = append(r.requests, recorded)
	for _, route := range r.routes {
		if route.Method != req.Method || route.Path != req.URL.Path {
			continue
		}
		w.Header().Set("Content-Type", "application/json")
		for k, v := range route.Headers {
			w.Header().Set(k, v)
		}
		status := route.Status
		if status == 0 {
			status = 200
		}
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(route.Body); err != nil {
			r.failure = err.Error()
		}
		return
	}
	r.failure = "unconfigured upstream route: " + req.Method + " " + req.URL.Path
	http.Error(w, "unconfigured parity route", 500)
}

func (r *upstreamRecorder) observe(output any) *Observation {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := &Observation{Requests: append([]RecordedRequest{}, r.requests...), Output: output}
	r.requests = nil
	return result
}

func callConnect(ctx context.Context, address string, input map[string]any) (any, error) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.User != nil {
		return nil, fmt.Errorf("Connect endpoint must use a permitted loopback random port")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || !permittedParityPort(port) {
		return nil, fmt.Errorf("Connect endpoint must use a permitted loopback random port")
	}
	body, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, "POST", address, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Connect-Protocol-Version", "1")
	client := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		var diagnostic struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if err := decodeJSON(io.LimitReader(response.Body, 64<<10), &diagnostic); err == nil {
			if len(diagnostic.Message) > 4096 {
				diagnostic.Message = diagnostic.Message[:4096]
			}
			return nil, fmt.Errorf("Connect HTTP status %d (%s): %s", response.StatusCode, diagnostic.Code, diagnostic.Message)
		}
		return nil, fmt.Errorf("Connect HTTP status %d", response.StatusCode)
	}
	var value any
	err = decodeJSON(io.LimitReader(response.Body, 20<<20), &value)
	return value, err
}

func recordRequest(r *http.Request) (RecordedRequest, error) {
	result := RecordedRequest{Host: r.Host, Method: r.Method, Path: r.URL.EscapedPath(), Query: r.URL.Query(), Headers: map[string][]string{}}
	for key, values := range r.Header {
		key = strings.ToLower(key)
		result.Headers[key] = append([]string{}, values...)
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, (20<<20)+1))
	if err != nil {
		return result, err
	}
	if len(body) > 20<<20 {
		return result, fmt.Errorf("request body exceeds recorder limit")
	}
	result.RawBody = string(body)
	if types := result.Headers["content-type"]; len(types) == 1 && isFormContentType(types[0]) {
		result.Body = string(body)
		return result, nil
	}
	if len(body) > 0 && decodeJSON(bytes.NewReader(body), &result.Body) != nil {
		result.Body = string(body)
	}
	return result, nil
}
