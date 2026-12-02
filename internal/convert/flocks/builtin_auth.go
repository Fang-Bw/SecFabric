package flocks

import (
	_ "embed"
	"encoding/json"
	"strings"

	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
)

//go:embed builtin_xdr_auth.json
var builtinXDRJSON []byte

func builtinAuth(p *pkgspec.Package, r *conv.Report, plugin string) bool {
	r.AuthStatus = "mapped"
	switch plugin {
	case "tdp-v3-3-10", "onesec-v2-8-2", "onesig-v2-5-3":
		key, ts, fn := "api_key", "auth_timestamp", "hmacSHA1Base64"
		if plugin == "tdp-v3-3-10" {
			fn = "hmacSHA256Base64"
		}
		if plugin == "onesig-v2-5-3" {
			key, ts = "apikey", "timestamp"
		}
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "query", Name: key, Value: "${secret.api_key}"}}
		signingField := "secret"
		if plugin != "onesig-v2-5-3" {
			signingField = "signing_secret"
			props := p.Connector.Credentials["properties"].(map[string]any)
			props[signingField] = props["secret"]
			delete(props, "secret")
			for i, key := range p.Connector.Credentials["required"].([]string) {
				if key == "secret" {
					p.Connector.Credentials["required"].([]string)[i] = signingField
				}
			}
		}
		signature := fn + "(secret." + signingField + ", secret.api_key + string(unixSeconds(now)))"
		if plugin != "onesig-v2-5-3" {
			signature += ".replace('+','-').replace('/','_').replace('=','')"
		}
		p.Connector.Templates = map[string]pkgspec.Template{"builtin_auth": {Request: pkgspec.Request{Query: map[string]any{ts: "${string(unixSeconds(now))}", "sign": "${" + signature + "}"}}}}
	case "ngsoc-v4-15-1":
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "header", Name: "NGSOC-Access-Token", Value: "${secret.access_token}"}}
		authLimitation(r, conv.ConverterGap, "NGSOC conversion fixes the documented /api/v1 prefix; alternate reverse-proxy prefixes require reviewing the generated paths.")
	case "onesandbox-v3":
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "query", Name: "apikey", Value: "${secret.apikey}"}}
	case "ngtip-v5-1-5":
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "query", Name: "apikey", Value: "${secret.query_apikey}"}}
		authLimitation(r, conv.ConverterGap, "TIP maps the query API on base_url. Platform credentials are mapped per operation in body/query. The optional separate query_base_url requires separate package configuration.")
	case "skyeye-v4-0-14-0-sp2":
		builtinSecrets(p, "cookie", "csrf_token")
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "header", Name: "Cookie", Value: "${secret.cookie}"}}
		p.Connector.Templates = map[string]pkgspec.Template{"builtin_auth": {Request: pkgspec.Request{Query: map[string]any{"csrf_token": "${secret.csrf_token}"}}}}
		authLimitation(r, conv.ProtocolGap, "SkyEye requires an externally established same-origin Cookie/CSRF pair. HTML token extraction, browser/session renewal and cookie-jar lifecycle are not mapped; login_key is not a bearer token. Default /skyeye/v1 prefix only; pre-encoded IP filters must be supplied.")
	case "sangfor-edr-webcli":
		builtinSecrets(p, "cookie", "login_token")
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "header", Name: "Cookie", Value: "${secret.cookie}"}}
		p.Connector.Templates = map[string]pkgspec.Template{"builtin_auth": {Request: pkgspec.Request{Query: map[string]any{"s": "${secret.login_token}"}}}}
		authLimitation(r, conv.ProtocolGap, "EDR requires an externally established matching Cookie/token pair. Browser state, OCR/captcha, interactive login and session refresh are not implemented by SFP.")
	case "sangfor-xdr-v2-2":
		builtinSecrets(p, "access_key", "secret_key")
		delete(p.Connector.Credentials["properties"].(map[string]any)["access_key"].(pkgspec.Schema), "x-sf-secret")
		// This is a self-authored declaration, shared as data with the converter;
		// no upstream module is imported or executed.
		if err := json.Unmarshal(builtinXDRJSON, &p.Connector.Auth); err != nil {
			panic(err)
		}
		p.Connector.HTTP.Headers["Content-Type"] = "application/json"
		p.Connector.HTTP.Headers["Accept-Encoding"] = "identity"
		authLimitation(r, conv.ProtocolGap, "XDR signing accepts pre-decoded AK/SK. Source auth_code AES-CBC decryption is not expressible by current SFP functions; supplying auth_code is deliberately not offered.")
	case "qingteng-v3-4-1-66":
		p.Connector.Auth = builtinQingtengAuth()
		authLimitation(r, conv.ConverterGap, "Qingteng converts only statically resolved routes. Supply scalar wire query values; source list/dictionary query normalization and the complete dynamic resource dispatcher remain manual.")
	case "sangfor-sip-v92":
		p.Connector.Auth = builtinSIPAuth()
		p.Connector.Templates = map[string]pkgspec.Template{"builtin_auth": {Request: pkgspec.Request{Query: map[string]any{"token": "${auth.token}"}}}}
		authLimitation(r, conv.ConverterGap, "SIP wire query must supply fromActionTime, toActionTime and maxCount explicitly; source time-window defaults and count caps are not inferred.")
	default:
		return false
	}
	r.Auth = p.Connector.Auth.Type
	return true
}
func builtinSecrets(p *pkgspec.Package, keys ...string) {
	props := p.Connector.Credentials["properties"].(map[string]any)
	for k := range props {
		if k != "base_url" && k != "tls_verify" {
			delete(props, k)
		}
	}
	required := []string{"base_url"}
	for _, k := range keys {
		props[k] = pkgspec.Schema{"type": "string", "minLength": 1, "x-sf-secret": true}
		required = append(required, k)
	}
	p.Connector.Credentials["required"] = required
}
func builtinQingtengAuth() pkgspec.Auth {
	return pkgspec.Auth{Type: "session", Session: pkgspec.SessionAuth{
		Login: pkgspec.Login{Request: pkgspec.Request{Method: "POST", Path: "/v1/api/auth", Body: map[string]any{"username": "${config.username}", "password": "${secret.password}"}}, Success: httpSuccess + " && (!has(resp.body.success) || resp.body.success != false) && (!has(resp.body.code) || resp.body.code in [0,200]) && has(resp.body.data.signKey) && resp.body.data.signKey != '' && has(resp.body.data.jwt) && resp.body.data.jwt != '' && has(resp.body.data.comId)", Extract: map[string]string{"sign_key": "resp.body.data.signKey", "token": "resp.body.data.jwt", "com_id": "string(resp.body.data.comId)"}},
		Apply: pkgspec.Apply{Sign: &pkgspec.SignAuth{Vars: pkgspec.OrderedExpressions{{Name: "ts", Expr: "string(unixSeconds(now))"}, {Name: "query", Expr: "input.query.map(k,k).sort().map(k,k + string(input.query[k])).join('')"}}, Headers: map[string]any{"comId": "${auth.com_id}", "timestamp": "${vars.ts}", "Authorization": "${'Bearer ' + auth.token}", "sign": "${sha1Hex(auth.com_id + (request.method == 'GET' ? vars.query : request.bodyText) + vars.ts + auth.sign_key)}"}}}, TTL: "1s", ReloginWhen: "resp.status == 401",
	}}
}
func builtinSIPAuth() pkgspec.Auth {
	return pkgspec.Auth{Type: "session", Session: pkgspec.SessionAuth{
		Login: pkgspec.Login{Request: pkgspec.Request{Method: "POST", Path: "/sangforinter/v1/auth/party/login", Query: map[string]any{"verify": "false"}, Body: map[string]any{"rand": "${unixMillis(now) % 2147483647}", "userName": "${config.username}", "clientProduct": "", "clientVersion": "", "clientId": 0, "desc": "0", "auth": "${sha1Hex(string(unixMillis(now) % 2147483647) + secret.password + 'sangfor3party' + config.username + '0')}", "platformName": "${config.platform_name}"}}, Success: httpSuccess + " && resp.body.code == 0 && has(resp.body.data.token) && resp.body.data.token != ''", Extract: map[string]string{"token": "resp.body.data.token"}}, TTL: "9m", ReloginWhen: "resp.status in [401,403]",
	}}
}
func isBuiltinPackage(p *pkgspec.Package) bool {
	return strings.Contains(p.Metadata.Source.Ref, ":.flocks/plugins/tools/device/")
}
