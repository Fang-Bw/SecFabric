// Package pkgspec loads and validates immutable SecFabric packages.
package pkgspec

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/dataquery/filter"
)

type Schema = map[string]any
type Localized = map[string]string
type CatalogIdentity struct {
	ID    string    `json:"id"`
	Title Localized `json:"title"`
}
type CatalogMetadata struct {
	DeviceVersions   []string        `json:"deviceVersions,omitempty"`
	VerificationNote Localized       `json:"verificationNote,omitempty"`
	Limitations      Localized       `json:"limitations,omitempty"`
	Category         string          `json:"category"`
	Vendor           CatalogIdentity `json:"vendor"`
	Product          CatalogIdentity `json:"product"`
	Tier             string          `json:"tier"`
	Sources          []string        `json:"sources"`
	Verification     string          `json:"verification"`
	Mock             string          `json:"mock,omitempty"`
	Tags             []string        `json:"tags"`
}
type Package struct {
	legacyStateTime bool `json:"-"`

	Interfaces     []InterfaceClassification `json:"-"`
	Catalog        *CatalogMetadata          `json:"catalog,omitempty"`
	Datasets       []Dataset                 `json:"-"`
	DataExtensions []datakind.Kind           `json:"-"`
	APIVersion     string                    `json:"apiVersion"`
	Kind           string                    `json:"kind"`
	Metadata       Metadata                  `json:"metadata"`
	Spec           PackageSpec               `json:"spec"`
	Connector      Connector                 `json:"-"`
	Operations     []Operation               `json:"-"`
	Definitions    []capability.Definition   `json:"-"`
	Bindings       []Binding                 `json:"-"`
	Probe          Probe                     `json:"-"`
	Cases          []TestCase                `json:"-"`
	Digest         string                    `json:"-"`
	Files          map[string][]byte         `json:"-"`
}
type PackageSpec struct {
	Engine string `json:"engine"`
}
type Metadata struct {
	Name            string       `json:"name"`
	Version         string       `json:"version"`
	DisplayName     Localized    `json:"displayName"`
	Description     Localized    `json:"description"`
	Vendor          string       `json:"vendor"`
	Product         string       `json:"product"`
	ProductVersions string       `json:"productVersions"`
	DeviceTypes     []string     `json:"deviceTypes"`
	License         string       `json:"license"`
	Redistributable bool         `json:"redistributable"`
	Source          Source       `json:"source"`
	Maintainers     []Maintainer `json:"maintainers"`
}
type Source struct {
	Kind            string `json:"kind"`
	From            string `json:"from"`
	Ref             string `json:"ref"`
	UpstreamLicense string `json:"upstreamLicense"`
}
type Maintainer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	URL   string `json:"url"`
}
type Connector struct {
	Transport   string              `json:"transport"`
	HTTP        HTTP                `json:"http"`
	SQL         SQLConnector        `json:"sql"`
	Credentials Schema              `json:"credentials"`
	Auth        Auth                `json:"auth"`
	Templates   map[string]Template `json:"templates"`
}

func (c Connector) AuthLabel() string {
	if c.Auth.Type != "" {
		return c.Auth.Type
	}
	if c.Transport == "sql" {
		return "sql"
	}
	return ""
}

type SQLConnector struct {
	Dialect          string            `json:"dialect"`
	Host             string            `json:"host"`
	Port             any               `json:"port,omitempty"`
	Database         string            `json:"database"`
	Username         string            `json:"username"`
	Password         string            `json:"password,omitempty"`
	TLSMode          any               `json:"tlsMode,omitempty"`
	ReadOnly         *bool             `json:"readOnly,omitempty"`
	Timeout          string            `json:"timeout,omitempty"`
	MaxOpenConns     int               `json:"maxOpenConns,omitempty"`
	MaxResponseBytes any               `json:"maxResponseBytes,omitempty"`
	RateLimit        RateLimit         `json:"rateLimit"`
	Params           map[string]string `json:"params,omitempty"`
}
type HTTP struct {
	BaseURL          string         `json:"baseURL"`
	TLSVerify        any            `json:"tlsVerify"`
	Timeout          string         `json:"timeout"`
	Headers          map[string]any `json:"headers"`
	RateLimit        RateLimit      `json:"rateLimit"`
	MaxConcurrency   int            `json:"maxConcurrency"`
	MaxResponseBytes any            `json:"maxResponseBytes"`
}
type RateLimit struct {
	RPS   float64 `json:"rps"`
	Burst int     `json:"burst"`
}
type Auth struct {
	Type    string      `json:"type"`
	Basic   BasicAuth   `json:"basic"`
	Bearer  BearerAuth  `json:"bearer"`
	APIKey  APIKeyAuth  `json:"apikey"`
	Session SessionAuth `json:"session"`
	Sign    SignAuth    `json:"sign"`
}
type BasicAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type BearerAuth struct {
	Token string `json:"token"`
}
type APIKeyAuth struct {
	In    string `json:"in"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

const MaxSessionBefore = 8

type SessionAuth struct {
	SkipIf      string         `json:"skipIf,omitempty"`
	Before      []LoginRequest `json:"before,omitempty"`
	Login       Login          `json:"login"`
	Apply       Apply          `json:"apply"`
	TTL         string         `json:"ttl"`
	ReloginWhen string         `json:"reloginWhen"`
	Logout      *Request       `json:"logout"`
}

// LoginRequest is a login or ordered session preflight request.
type LoginRequest = Login

type Login struct {
	Request
	Success string            `json:"success"`
	Extract map[string]string `json:"extract"`
}
type Apply struct {
	Cookies map[string]any `json:"cookies"`
	Headers map[string]any `json:"headers"`
	Sign    *SignAuth      `json:"sign,omitempty"`
}
type NamedExpr struct {
	Name string
	Expr string
}
type OrderedExpressions []NamedExpr

func (o *OrderedExpressions) UnmarshalJSON(b []byte) error {
	d := json.NewDecoder(strings.NewReader(string(b)))
	if _, err := d.Token(); err != nil {
		return err
	}
	for d.More() {
		k, err := d.Token()
		if err != nil {
			return err
		}
		var s string
		if err = d.Decode(&s); err != nil {
			return err
		}
		*o = append(*o, NamedExpr{Name: k.(string), Expr: s})
	}
	_, err := d.Token()
	return err
}

type SignAuth struct {
	Vars    OrderedExpressions `json:"vars"`
	Headers map[string]any     `json:"headers"`
}
type Request struct {
	OptionalHeaders []string        `json:"optionalHeaders"`
	Encoding        string          `json:"encoding,omitempty"`
	Template        string          `json:"template"`
	Params          map[string]any  `json:"params"`
	Method          string          `json:"method"`
	Path            string          `json:"path"`
	Query           map[string]any  `json:"query"`
	Headers         map[string]any  `json:"headers"`
	Body            any             `json:"body"`
	Present         map[string]bool `json:"-"`
}

func (r *Request) UnmarshalJSON(b []byte) error {
	type plain Request
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}
	*r = Request(p)
	r.Present = map[string]bool{}
	for k := range fields {
		r.Present[k] = true
	}
	return nil
}

// Login has an embedded Request with custom unmarshalling; decode its extra fields explicitly.
func (l *Login) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, &l.Request); err != nil {
		return err
	}
	var extra struct {
		Success string            `json:"success"`
		Extract map[string]string `json:"extract"`
	}
	if err := json.Unmarshal(b, &extra); err != nil {
		return err
	}
	l.Success = extra.Success
	l.Extract = extra.Extract
	return nil
}

type ResponseDecrypt struct {
	Field            string `json:"field,omitempty"`
	Encoding         string `json:"encoding,omitempty"`
	StripPrefixBytes int    `json:"stripPrefixBytes,omitempty"`
	Algorithm        string `json:"algorithm"`
	Key              string `json:"key"`
	IV               string `json:"iv"`
	KeyMode          string `json:"keyMode,omitempty"`
	Padding          string `json:"padding,omitempty"`
	OutputFormat     string `json:"outputFormat,omitempty"`
}

type Response struct {
	Success string            `json:"success"`
	Error   map[string]string `json:"error"`
	Decrypt *ResponseDecrypt  `json:"decrypt,omitempty"`
	Data    string            `json:"data"`
	Items   string            `json:"items"`
	Total   string            `json:"total"`
}
type Template struct {
	Request
	Response Response `json:"response"`
}

func (t *Template) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, &t.Request); err != nil {
		return err
	}
	var extra struct {
		Response Response `json:"response"`
	}
	if err := json.Unmarshal(b, &extra); err != nil {
		return err
	}
	t.Response = extra.Response
	return nil
}

type Operation struct {
	DeviceEvidence
	Compose    *Composition `json:"compose,omitempty"`
	SQL        *SQLQuery    `json:"sql,omitempty"`
	Auth       string       `json:"auth,omitempty"`
	ID         string       `json:"id"`
	Title      Localized    `json:"title"`
	Kind       string       `json:"kind"`
	Risk       string       `json:"risk"`
	Idempotent bool         `json:"idempotent"`
	Tags       []string     `json:"tags"`
	SourceRef  string       `json:"sourceRef"`
	Input      Schema       `json:"input"`
	Output     Schema       `json:"output"`
	Request    Request      `json:"request"`
	Response   Response     `json:"response"`
	Pagination *Pagination  `json:"pagination"`
	File       string       `json:"-"`
}

type SQLIdentifier struct {
	FromConfig string `json:"fromConfig,omitempty"`
	Default    string `json:"default"`
}

type SQLQuery struct {
	Select          string                   `json:"select"`
	Args            []string                 `json:"args,omitempty"`
	Where           []SQLWhere               `json:"where,omitempty"`
	GroupBy         string                   `json:"groupBy,omitempty"`
	OrderBy         string                   `json:"orderBy,omitempty"`
	Identifiers     map[string]SQLIdentifier `json:"identifiers,omitempty"`
	RequirePushdown bool                     `json:"requirePushdown,omitempty"`
}

type SQLWhere struct {
	When   string   `json:"when,omitempty"`
	Clause string   `json:"clause"`
	Args   []string `json:"args,omitempty"`
}

// Composition joins bounded readonly HTTP results without adding an outbound path.
type Composition struct {
	Steps []Step `json:"steps"`
	Items string `json:"items"`
}
type Pagination struct {
	In          string `json:"in,omitempty"`
	Type        string `json:"type"`
	OffsetParam string `json:"offsetParam"`
	LimitParam  string `json:"limitParam"`
	PageParam   string `json:"pageParam"`
	CursorParam string `json:"cursorParam"`
	NextCursor  string `json:"nextCursor"`
	HasMore     string `json:"hasMore,omitempty"`
	PageSize    int    `json:"pageSize"`
	MaxPages    int    `json:"maxPages"`
	StartPage   int    `json:"startPage"`
}
type Binding struct {
	DeviceEvidence
	Irreversible Localized  `json:"irreversible,omitempty"`
	FieldSource  string     `json:"fieldSource,omitempty"`
	Capability   string     `json:"capability"`
	Precheck     []Precheck `json:"precheck"`
	Snapshot     *Step      `json:"snapshot"`
	Steps        []Step     `json:"steps"`
	Output       any        `json:"output"`
	Verify       *Verify    `json:"verify"`
	Rollback     []Step     `json:"rollback"`
	OnVerifyFail string     `json:"onVerifyFail"`
	Risk         string     `json:"-"`
}
type Precheck struct {
	Expr    string `json:"expr"`
	Message string `json:"message"`
}
type Step struct {
	ID        string         `json:"id"`
	Operation string         `json:"operation"`
	Input     map[string]any `json:"input"`
	SkipIf    string         `json:"skipIf"`
}
type Verify struct {
	Operation string         `json:"operation"`
	Input     map[string]any `json:"input"`
	Assert    string         `json:"assert"`
}
type Probe struct {
	Operation   string         `json:"operation"`
	Input       map[string]any `json:"input"`
	Assert      string         `json:"assert"`
	VersionExpr string         `json:"versionExpr"`
}
type TestCase struct {
	Now        string          `json:"now,omitempty"`
	Dataset    string          `json:"dataset"`
	Filter     filter.Node     `json:"filter,omitempty"`
	Time       filter.TimeSpec `json:"time,omitempty"`
	Tags       []string        `json:"tags,omitempty"`
	Name       string          `json:"name"`
	Operation  string          `json:"operation"`
	Capability string          `json:"capability"`
	Probe      bool            `json:"probe"`
	Config     map[string]any  `json:"config"`
	Secret     map[string]any  `json:"secret"`
	Input      map[string]any  `json:"input"`
	Mock       []MockRule      `json:"mock"`
	SQLMock    *SQLMock        `json:"sqlMock,omitempty"`
	Expect     Expect          `json:"expect"`
	File       string          `json:"-"`
}

type SQLMock struct {
	Schema  []string       `json:"schema,omitempty"`
	Seed    []string       `json:"seed,omitempty"`
	Queries []SQLMockQuery `json:"queries,omitempty"`
}

type SQLMockQuery struct {
	Match string           `json:"match"`
	Args  []any            `json:"args,omitempty"`
	Rows  []map[string]any `json:"rows,omitempty"`
	Error string           `json:"error,omitempty"`
}
type Expect struct {
	Rows     []map[string]any `json:"rows"`
	Input    map[string]any   `json:"input"`
	Rollback bool             `json:"rollback,omitempty"`
	Success  bool             `json:"success"`
	Assert   string           `json:"assert"`
	Verify   bool             `json:"verify"`
	Code     string           `json:"code"`
}
type MockRule struct {
	Match   MockMatch    `json:"match"`
	Respond MockResponse `json:"respond"`
	Times   *int         `json:"times"`
}
type MockMatch struct {
	Method   string         `json:"method"`
	Path     string         `json:"path"`
	Query    map[string]any `json:"query"`
	Headers  map[string]any `json:"headers"`
	Cookies  map[string]any `json:"cookies"`
	BodyJSON any            `json:"bodyJSON"`
}
type MockResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    any               `json:"body"`
	DelayMs int               `json:"delayMs"`
}
type Issue struct {
	File    string `json:"file"`
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (i Issue) String() string {
	return fmt.Sprintf("%s:%s [%s] %s", i.File, i.Path, i.Code, i.Message)
}

type Report struct {
	Errors   []Issue `json:"errors"`
	Warnings []Issue `json:"warnings"`
}

func (r Report) String() string {
	var s []string
	for _, i := range r.Errors {
		s = append(s, i.String())
	}
	for _, i := range r.Warnings {
		s = append(s, i.String())
	}
	return strings.Join(s, "\n")
}
func (p *Package) Operation(id string) (Operation, bool) {
	for _, o := range p.Operations {
		if o.ID == id {
			return o, true
		}
	}
	return Operation{}, false
}

// Capability resolves the builtin dictionary first, then this package's definitions.
func (p *Package) Capability(id string) (capability.Definition, bool) {
	if p == nil {
		return capability.Lookup(id)
	}
	return capability.Resolve(id, p.Definitions)
}
