package pkgspec

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/JimWen/secfabric/internal/capability"
	"github.com/JimWen/secfabric/internal/expr"
	"github.com/JimWen/secfabric/internal/schema"
)

type validator struct {
	p        *Package
	r        *Report
	e        *expr.Engine
	ops      map[string]bool
	bindings map[string]bool
}

func validate(p *Package, r *Report) {
	v := validator{p: p, r: r, e: expr.New(expr.Options{}), ops: map[string]bool{}, bindings: map[string]bool{}}
	for _, o := range p.Operations {
		if v.ops[o.ID] {
			v.issue(o.File, "operations", "duplicate", "duplicate operation id: "+o.ID)
		}
		v.ops[o.ID] = true
	}
	for _, b := range p.Bindings {
		if v.bindings[b.Capability] {
			v.issue("capabilities.yaml", "bindings", "duplicate", "duplicate capability binding")
		}
		v.bindings[b.Capability] = true
	}
	v.definitions()
	v.connector()
	for i := range p.Operations {
		v.operation(&p.Operations[i], i)
	}
	for i := range p.Bindings {
		v.binding(&p.Bindings[i], i)
	}
	v.interfaces()
	validateDatasets(p, r)
	v.tests()
	v.sourceLicense()

}
func (v *validator) issue(file, path, code, message string) {
	v.r.Errors = append(v.r.Errors, Issue{file, path, code, message})
}
func (v *validator) expression(file, path, source string, stage expr.Stage) {
	if source == "" {
		return
	}
	program, err := v.e.Compile(stage, source)
	if err == nil && protectedStage(stage) && program.Uses("secret") {
		err = fmt.Errorf("secret identifiers are forbidden in output expressions")
	}
	if err != nil {
		v.issue(file, path, "expression", err.Error())
	}
}
func (v *validator) value(file, path string, value any, stage expr.Stage, isPath bool) {
	compiled, err := v.e.Value(stage, value, isPath)
	if err == nil && protectedStage(stage) && compiled.Uses("secret") {
		err = fmt.Errorf("secret identifiers are forbidden in output expressions")
	}
	if err != nil {
		v.issue(file, path, "expression", err.Error())
	}
}
func (v *validator) reference(file, path, id string) {
	if !v.ops[id] {
		v.issue(file, path, "reference", "operation not found: "+id)
	}
}
func (v *validator) jsonSchema(file, path string, s Schema) {
	if s == nil {
		return
	}
	if _, err := schema.Compile(s); err != nil {
		v.issue(file, path, "schema", err.Error())
	}
}
func (v *validator) connector() {
	c := v.p.Connector
	file := "connector.yaml"
	v.jsonSchema(file, "credentials", c.Credentials)
	v.secretFields(file, "credentials", c.Credentials)
	if err := schema.CredentialPaths(c.Credentials); err != nil {
		v.issue(file, "credentials", "secret-location", err.Error())
	}
	if c.Transport == "sql" {
		v.sqlConnector(c)
		return
	}
	v.value(file, "http.baseURL", c.HTTP.BaseURL, expr.Authentication, false)
	v.value(file, "http.tlsVerify", c.HTTP.TLSVerify, expr.Authentication, false)
	v.value(file, "http.headers", c.HTTP.Headers, expr.Request, false)
	v.duration(file, "http.timeout", c.HTTP.Timeout)
	v.duration(file, "auth.session.ttl", c.Auth.Session.TTL)
	if _, err := ResponseLimit(c.HTTP.MaxResponseBytes); err != nil {
		v.issue(file, "http.maxResponseBytes", "limit", err.Error())
	}
	for name, t := range c.Templates {
		v.request(file, "templates."+name, t.Request, expr.Request)
		v.response(file, "templates."+name+".response", t.Response)
	}
	v.authentication(c.Auth)
}
func (v *validator) secretFields(file, path string, value any) {
	if list, ok := value.([]any); ok {
		for i, item := range list {
			v.secretFields(file, fmt.Sprintf("%s[%d]", path, i), item)
		}
		return
	}
	object, ok := value.(map[string]any)
	if !ok {
		return
	}
	if object["x-sf-secret"] == true && object["type"] != "string" {
		v.issue(file, path, "secret-type", "secret fields must have type string")
	}
	for key, child := range object {
		v.secretFields(file, path+"."+key, child)
	}
}
func (v *validator) duration(file, path, s string) {
	if s == "" {
		return
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		v.issue(file, path, "duration", "expected a positive Go duration")
	}
}
func (v *validator) authentication(a Auth) {
	f := "connector.yaml"
	base := "auth." + a.Type
	switch a.Type {
	case "basic":
		v.value(f, base+".username", a.Basic.Username, expr.Authentication, false)
		v.value(f, base+".password", a.Basic.Password, expr.Authentication, false)
	case "bearer":
		v.value(f, base+".token", a.Bearer.Token, expr.Authentication, false)
	case "apikey":
		v.value(f, base+".value", a.APIKey.Value, expr.Authentication, false)
	case "session":
		s := a.Session
		v.expression(f, base+".skipIf", s.SkipIf, expr.Authentication)
		for i, before := range s.Before {
			v.login(f, fmt.Sprintf("%s.before[%d]", base, i), before)
		}
		v.login(f, base+".login", s.Login)
		v.value(f, base+".apply.cookies", s.Apply.Cookies, expr.Request, false)
		v.value(f, base+".apply.headers", s.Apply.Headers, expr.Request, false)
		if s.Apply.Sign != nil {
			v.sign(f, base+".apply.sign", *s.Apply.Sign)
		}
		v.expression(f, base+".reloginWhen", s.ReloginWhen, expr.LoginResponse)
		if s.Logout != nil {
			v.request(f, base+".logout", *s.Logout, expr.Request)
		}
	case "sign":
		v.sign(f, base, a.Sign)
	}
}

func (v *validator) sign(file, base string, sign SignAuth) {
	for _, variable := range sign.Vars {
		v.expression(file, base+".vars."+variable.Name, variable.Expr, expr.Signature)
	}
	v.value(file, base+".headers", sign.Headers, expr.Signature, false)
}
func (v *validator) login(file, path string, login LoginRequest) {
	v.request(file, path, login.Request, expr.Authentication)
	v.expression(file, path+".success", login.Success, expr.LoginResponse)
	for key, source := range login.Extract {
		v.expression(file, path+".extract."+key, source, expr.LoginResponse)
	}
}

func (v *validator) operation(o *Operation, i int) {
	path := fmt.Sprintf("operations[%d]", i)
	if o.Risk == "" {
		if o.Kind == "readonly" {
			o.Risk = "L0"
		} else {
			o.Risk = "L2"
		}
	}
	if o.Kind == "readonly" && o.Risk != "L0" {
		v.issue(o.File, path+".risk", "risk", "readonly operations must be L0")
	}
	v.jsonSchema(o.File, path+".input", o.Input)
	v.jsonSchema(o.File, path+".output", o.Output)
	if o.Compose != nil {
		v.composition(*o, path)
		return
	}
	if v.p.Connector.Transport == "sql" {
		v.sqlOperation(o, path)
		return
	}
	if o.SQL != nil {
		v.issue(o.File, path+".sql", "transport", "sql operations require connector transport: sql")
		return
	}
	if o.Request.Template != "" {
		if _, ok := v.p.Connector.Templates[o.Request.Template]; !ok {
			v.issue(o.File, path+".request.template", "reference", "request template not found")
		}
	}
	v.request(o.File, path+".request", o.Request, expr.Request)
	v.response(o.File, path+".response", o.Response)
	merged := Merge(v.p.Connector, *o)
	v.requestEncoding(o.File, path+".request", merged.Request)
	if merged.Request.Method == "" || merged.Request.Path == "" {
		v.issue(o.File, path+".request", "required", "method and path are required after template merge")
	}
	if o.Pagination != nil {
		v.expression(o.File, path+".pagination.nextCursor", o.Pagination.NextCursor, expr.Response)
		v.expression(o.File, path+".pagination.hasMore", o.Pagination.HasMore, expr.Response)
		if o.Pagination.HasMore != "" && o.Pagination.Type == "cursor" {
			v.issue(o.File, path+".pagination.hasMore", "pagination", "hasMore applies only to offset or page pagination")
		}
		if o.Pagination.Type == "cursor" && o.Pagination.NextCursor == "" {
			v.issue(o.File, path+".pagination.nextCursor", "required", "cursor pagination requires nextCursor")
		}
	}
}
func (v *validator) request(file, path string, r Request, stage expr.Stage) {
	v.requestEncoding(file, path, r)
	v.value(file, path+".method", r.Method, stage, false)
	v.value(file, path+".path", r.Path, stage, true)
	v.value(file, path+".query", r.Query, stage, false)
	v.value(file, path+".headers", r.Headers, stage, false)
	v.value(file, path+".body", r.Body, stage, false)
	v.value(file, path+".params", r.Params, stage, false)
}
func (v *validator) response(file, path string, r Response) {
	for k, s := range map[string]string{"success": r.Success, "data": r.Data, "items": r.Items, "total": r.Total} {
		v.expression(file, path+"."+k, s, expr.Response)
	}
	for k, s := range r.Error {
		v.expression(file, path+".error."+k, s, expr.Response)
	}
	if r.Decrypt != nil {
		v.responseDecrypt(file, path+".decrypt", *r.Decrypt)
	}
}

func (v *validator) responseDecrypt(file, path string, d ResponseDecrypt) {
	// Key and IV are evaluated in the Authentication stage by the executor's
	// response decoder so response CEL expressions never gain access to secret.*.
	v.decryptCredential(file, path+".key", d.Key)
	v.decryptCredential(file, path+".iv", d.IV)
}

func (v *validator) decryptCredential(file, path, value string) {
	compiled, err := v.e.Value(expr.Authentication, value, false)
	if err != nil {
		v.issue(file, path, "expression", err.Error())
		return
	}
	if !compiled.Uses("secret") && !compiled.Uses("auth") {
		v.issue(file, path, "decrypt-credential", "response.decrypt key and iv must reference secret or auth fields")
	}
}

var extensionCapability = regexp.MustCompile(`^x-[a-z0-9]+(-[a-z0-9]+)*\.[a-z0-9_]+(\.[a-z0-9_]+)*$`)

func (v *validator) definitions() {
	seen := map[string]bool{}
	for i, d := range v.p.Definitions {
		path := fmt.Sprintf("definitions[%d]", i)
		if _, builtin := capability.Lookup(d.ID); builtin {
			v.issue("capabilities.yaml", path+".id", "builtin", "custom definitions cannot override builtin capabilities")
		}
		if !extensionCapability.MatchString(d.ID) || !strings.HasPrefix(d.ID, "x-"+v.p.Metadata.Vendor+".") {
			v.issue("capabilities.yaml", path+".id", "vendor", "custom capability must use the package vendor prefix x-<vendor>.")
		}
		if seen[d.ID] {
			v.issue("capabilities.yaml", path+".id", "duplicate", "duplicate capability definition")
		}
		seen[d.ID] = true
		if d.Effect != "" {
			v.issue("capabilities.yaml", path+".effect", "effect", "only built-in capabilities may declare effect")
		}
		if d.Kind == "readonly" && d.Risk != "L0" || d.Kind == "mutation" && d.Risk == "L0" {
			v.issue("capabilities.yaml", path+".risk", "risk", "readonly capabilities require L0; mutation capabilities require at least L1")
		}
		v.targetSchema("capabilities.yaml", path+".input", d)
		v.jsonSchema("capabilities.yaml", path+".input", d.Input)
		v.jsonSchema("capabilities.yaml", path+".output", d.Output)
	}
}

func (v *validator) binding(b *Binding, i int) {
	f := "capabilities.yaml"
	path := fmt.Sprintf("bindings[%d]", i)
	definition, found := v.p.Capability(b.Capability)
	if !found {
		v.issue(f, path+".capability", "reference", "unknown capability")
	}
	if _, builtin := capability.Lookup(b.Capability); builtin {
		v.targetSchema(f, path+".input", definition)
	}
	if len(b.Irreversible) > 0 && (definition.Kind != "mutation" || len(b.Rollback) > 0) {
		v.issue(f, path+".irreversible", "irreversible", "Only mutation bindings without rollback may declare an irreversible effect")
	}
	b.Risk = definition.Risk
	if !found {
		b.Risk = "L2"
	}
	if definition.Risk == "L1" && (b.Verify == nil || len(b.Rollback) == 0) && !capability.IsCollaboration(definition.ID) {
		b.Risk = "L2"
		v.r.Warnings = append(v.r.Warnings, Issue{f, path, "risk-elevated", "L1 mutation binding requires verify and rollback; elevated to L2"})
	}
	for i, p := range b.Precheck {
		v.expression(f, fmt.Sprintf("%s.precheck[%d].expr", path, i), p.Expr, expr.Binding)
	}
	if b.Snapshot != nil {
		v.step(f, path+".snapshot", *b.Snapshot)
	}
	v.steps(f, path+".steps", b.Steps)
	v.steps(f, path+".rollback", b.Rollback)
	for j, rollback := range b.Rollback {
		for _, apply := range b.Steps {
			if rollback.ID == apply.ID {
				v.issue(f, fmt.Sprintf("%s.rollback[%d].id", path, j), "duplicate", "rollback id must not shadow an apply step")
			}
		}
	}
	if b.Snapshot != nil {
		v.readonlyReference(f, path+".snapshot.operation", b.Snapshot.Operation)
	}
	if b.Verify != nil {
		v.readonlyReference(f, path+".verify.operation", b.Verify.Operation)
	}
	v.value(f, path+".output", b.Output, expr.Binding, false)
	if b.Verify != nil {
		v.reference(f, path+".verify.operation", b.Verify.Operation)
		v.value(f, path+".verify.input", b.Verify.Input, expr.Binding, false)
		v.expression(f, path+".verify.assert", b.Verify.Assert, expr.Verification)
	}
}
func (v *validator) steps(f, path string, steps []Step) {
	seen := map[string]bool{}
	for i, s := range steps {
		p := fmt.Sprintf("%s[%d]", path, i)
		if s.ID == "" || seen[s.ID] {
			v.issue(f, p+".id", "duplicate", "step id is empty or duplicated")
		}
		seen[s.ID] = true
		v.step(f, p, s)
	}
}
func (v *validator) step(f, path string, s Step) {
	v.reference(f, path+".operation", s.Operation)
	v.value(f, path+".input", s.Input, expr.Binding, false)
	v.expression(f, path+".skipIf", s.SkipIf, expr.Binding)
}
func (v *validator) tests() {
	p := v.p.Probe
	v.reference("tests/probe.yaml", "probe.operation", p.Operation)
	v.value("tests/probe.yaml", "probe.input", p.Input, expr.Request, false)
	v.expression("tests/probe.yaml", "probe.assert", p.Assert, expr.Assertion)
	v.expression("tests/probe.yaml", "probe.versionExpr", p.VersionExpr, expr.Assertion)
	covered := map[string]bool{}
	names := map[string]bool{}
	for i, c := range v.p.Cases {
		v.testCase(c, i)
		if c.Operation != "" {
			covered[c.Operation] = true
		}
		if names[c.Name] {
			v.issue(c.File, "cases.name", "duplicate", "duplicate case name")
		}
		names[c.Name] = true
	}
	for _, o := range v.p.Operations {
		if o.Kind == "mutation" && !covered[o.ID] {
			v.issue(o.File, "operations."+o.ID, "coverage", "mutation operation requires an offline case")
		}
	}
}
func (v *validator) testCase(c TestCase, i int) {
	path := fmt.Sprintf("cases[%d]", i)
	if c.Operation != "" {
		v.reference(c.File, path+".operation", c.Operation)
	}
	if c.Capability != "" && !v.bindings[c.Capability] {
		v.issue(c.File, path+".capability", "reference", "capability binding not found")
	}
	v.expression(c.File, path+".expect.assert", c.Expect.Assert, expr.Assertion)
}

// ResponseLimit accepts integer bytes or explicit KiB/MiB units.
func ResponseLimit(v any) (int64, error) {
	if v == nil {
		return 20 * 1024 * 1024, nil
	}
	var n int64
	switch x := v.(type) {
	case int:
		n = int64(x)
	case int64:
		n = x
	case float64:
		if x != float64(int64(x)) {
			return 0, fmt.Errorf("invalid response limit")
		}
		n = int64(x)
	case string:
		scale := int64(1)
		if strings.HasSuffix(x, "MiB") {
			scale = 1024 * 1024
			x = strings.TrimSuffix(x, "MiB")
		} else if strings.HasSuffix(x, "KiB") {
			scale = 1024
			x = strings.TrimSuffix(x, "KiB")
		}
		parsed, err := strconv.ParseInt(x, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid response limit")
		}
		if parsed > 100*1024*1024/scale {
			return 0, fmt.Errorf("response limit exceeds 100MiB")
		}
		n = parsed * scale
	default:
		return 0, fmt.Errorf("invalid response limit")
	}
	if n <= 0 || n > 100*1024*1024 {
		return 0, fmt.Errorf("response limit must be 1..100MiB")
	}
	return n, nil
}

func (v *validator) sourceLicense() {
	if v.p.Metadata.Source.Kind != "converted" {
		return
	}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		if _, ok := v.p.Files[name]; !ok {
			v.issue(name, "$", "required", "converted packages require license and notice")
		}
	}
}

func protectedStage(stage expr.Stage) bool {
	return stage == expr.Response || stage == expr.Binding || stage == expr.Verification || stage == expr.Assertion || stage == expr.LoginResponse
}

func (v *validator) readonlyReference(f, path, id string) {
	if op, ok := v.p.Operation(id); ok && op.Kind != "readonly" {
		v.issue(f, path, "kind", "snapshot and verify operations must be readonly")
	}
}

func (v *validator) targetSchema(file, path string, definition capability.Definition) {
	fields, err := capability.TargetFields(definition.Input)
	if err != nil {
		v.issue(file, path, "SF_CAPABILITY_TARGET_INVALID", err.Error())
		return
	}
	if definition.Kind == "mutation" && len(fields) == 0 && !capability.IsCollaboration(definition.ID) {
		v.issue(file, path, "SF_CAPABILITY_TARGET_REQUIRED", "mutation input requires at least one x-sf-target property")
	}
}
