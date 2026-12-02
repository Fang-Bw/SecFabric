package flocks

import (
	conv "github.com/JimWen/secfabric/internal/convert"
	"github.com/JimWen/secfabric/internal/pkgspec"
	"strings"
)

const httpSuccess = "resp.status >= 200 && resp.status < 300"

func auth(p *pkgspec.Package, r *conv.Report, name string) {
	r.AuthStatus = "mapped"
	switch {
	case strings.HasPrefix(name, "360-fw"):
		p.Connector.Auth = fw360Auth()
		authLimitation(r, conv.ProtocolGap, "360 FW upstream transport/protocol-error-triggered relogin is not expressible by response-only reloginWhen; the mapped flow covers HTTP and parsed JSON expiry responses.")
		r.Warnings = append(r.Warnings, "Network-error-triggered relogin is not reproduced; HTTP and JSON authentication-expiry responses trigger one relogin. Preserve the provider base URL /API prefix.")
	case strings.HasPrefix(name, "360-waf"):
		p.Connector.Auth = waf360Auth()
		authLimitation(r, conv.ProtocolGap, "360 WAF upstream connection-error-triggered relogin is not expressible by response-only reloginWhen; JSON exception expiry is mapped.")
		r.Warnings = append(r.Warnings, "session.logout is declared; automatic logout/cache invalidation and network-error-triggered relogin are not executor lifecycle features.")
	case strings.HasPrefix(name, "huorong"):
		p.Connector.Auth = huorongAuth()
		p.Connector.HTTP.Headers["Content-Type"] = "application/json;charset=UTF-8"
	case strings.HasPrefix(name, "huaweicloud"):
		p.Connector.Auth = HuaweiAuth()
		huaweiCredentials(p)
		authLimitation(r, conv.ConverterGap, "Huawei maps AK/SK authentication only. The upstream X-Auth-Token alternative is expressible with apikey but is not selected by this converter; the misleading token field is removed and AK/SK are required.")
	case strings.HasPrefix(name, "onesig"):
		p.Connector.Auth = OneSIGAuth(strings.Contains(name, "20250710"))
		authLimitation(r, conv.ProtocolGap, "OneSIG mapping assumes static same-origin session cookies. Before/login cookies are merged by name; business-response rotation and full CookieJar Domain/Path/Secure/Expires/Max-Age behavior are not modeled. See handler CookieJar and request paths; no complete cookie-jar compatibility is claimed.")
		authLimitation(r, conv.ProtocolGap, "OneSIG interactive CAPTCHA/TOTP and post-login challenges require an interactive authentication lifecycle not modeled by session.before; those branches fail closed.")
		authLimitation(r, conv.ConverterGap, "OneSIG optional per-business-request encrypt_fields and forced-password-change actions require separate operation/capability mappings; they are not covered by default body passthrough. Existing RSA and steps can express the finite flows; R5 governance execution remains separate.")
		p.Connector.HTTP.BaseURL = "${config.base_url + default(config.api_prefix, '')}"
		r.Warnings = append(r.Warnings, "Mapped automatic login requires CAPTCHA and TOTP disabled, as the upstream unattended login does. Interactive challenge handling and automatic logout/cache invalidation are not implemented. Preserve api_prefix when configuring the device.")
	case strings.HasPrefix(name, "chaitin-safeline"):
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "header", Name: "API-TOKEN", Value: "${secret.api_token}"}}
	case strings.HasPrefix(name, "chaitin-dongjian"):
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "header", Name: "token", Value: "${secret.token}"}}
	case strings.HasPrefix(name, "chaitin-muyun"):
		p.Connector.Auth = pkgspec.Auth{Type: "apikey", APIKey: pkgspec.APIKeyAuth{In: "header", Name: "Cookie", Value: "API-Token=${secret.api_token}"}}
		p.Connector.HTTP.Headers["X-CW-OID"] = "${config.org_id}"
	case strings.HasPrefix(name, "sangfor-atrust"):
		p.Connector.Auth = atrustAuth()
		p.Connector.HTTP.Headers["Cookie"] = "locale=zh-cn"
		r.Warnings = append(r.Warnings, "aTrust signs the sorted unescaped query from input.query, as the upstream handler does. Provide language explicitly in query.lang when needed; the optional upstream per-route lang injection is not applied.")
		r.Entries = append(r.Entries, conv.Entry{Source: "optional lang default", Status: conv.NeedsManual, Category: conv.Other, Reason: "Per-route optional language defaults must be supplied in input.query.lang", Note: true})
	case strings.HasPrefix(name, "sangfor-af"):
		p.Connector.Auth = pkgspec.Auth{Type: "session", Session: pkgspec.SessionAuth{
			Login: pkgspec.Login{Request: pkgspec.Request{Method: "POST", Path: "/api/v1/namespaces/public/login", Body: map[string]any{"name": "${secret.username}", "password": "${secret.password}"}}, Success: httpSuccess + " && resp.body.code == 0 && has(resp.body.data) && has(resp.body.data.loginResult) && has(resp.body.data.loginResult.token) && type(resp.body.data.loginResult.token) == string && resp.body.data.loginResult.token.trim() != ''", Extract: map[string]string{"token": "resp.body.data.loginResult.token"}},
			Apply: pkgspec.Apply{Cookies: map[string]any{"token": "${auth.token}"}}, TTL: "9m", ReloginWhen: "resp.status == 401 || (has(resp.body.code) && resp.body.code == 401)",
		}}
		r.Warnings = append(r.Warnings, "AF uses lazy session expiry/relogin; upstream proactive keepalive and logout cache invalidation are not reproduced. Login is authentication, not a standalone token-returning operation.")
	case strings.HasPrefix(name, "secgate3600"):
		success := httpSuccess + " && ((has(resp.body.success) && resp.body.success == true) || (has(resp.body.head) && has(resp.body.head.error_code) && string(resp.body.head.error_code) in ['0','success']) || (has(resp.body.error_code) && string(resp.body.error_code) in ['0','success']) || (has(resp.body.result) && has(resp.body.result.error_code) && string(resp.body.result.error_code) in ['0','success']))"
		tokenExpr := "has(resp.body.result) && has(resp.body.result.token) && type(resp.body.result.token) == string && resp.body.result.token.trim() != '' ? resp.body.result.token.trim() : (has(resp.body.token) && type(resp.body.token) == string ? resp.body.token.trim() : '')"
		p.Connector.Auth = pkgspec.Auth{Type: "session", Session: pkgspec.SessionAuth{
			Login: pkgspec.Login{Request: pkgspec.Request{Method: "POST", Path: "/v1.0/login", Body: map[string]any{"username": "${secret.username}", "password": "${secret.password}"}}, Success: success + " && (" + tokenExpr + ") != ''", Extract: map[string]string{"token": tokenExpr, "session": "'set-cookie' in resp.headers ? resp.headers['set-cookie'].split(',').map(c, c.split(';')[0].trim()).filter(c, c.startsWith('PHPSESSID=')).join('; ') : ''"}},
			Apply: pkgspec.Apply{Headers: map[string]any{"Cookie": "${auth.session + (auth.session == '' ? '' : '; ') + 'token=' + auth.token}"}}, TTL: "9m", ReloginWhen: "resp.status == 401",
		}}
		p.Connector.Templates = map[string]pkgspec.Template{"rest_envelope": {Request: pkgspec.Request{Method: "POST", Path: "/v1.0/rest/", Body: []any{map[string]any{"head": map[string]any{"module": "${op.params.module}", "function": "${op.params.function}", "page_index": "${input.page}", "page_size": "${input.page_size}"}, "body": "${input.body}"}}}, Response: pkgspec.Response{Success: success, Data: "resp.body", Error: map[string]string{"code": "has(resp.body.error_code) ? string(resp.body.error_code) : 'RPC_ERROR'", "message": "has(resp.body.message) ? string(resp.body.message) : 'SecGate RPC request failed'"}}}}
	default:
		r.AuthStatus = conv.ConverterGap
		r.Warnings = append(r.Warnings, "AUTHENTICATION INCOMPLETE: auth:none is a transport skeleton. No authenticated device compatibility is claimed. Authentication requires a converter mapping; no protocol limitation is inferred.")
		r.Entries = append(r.Entries, conv.Entry{Source: "handler authentication", Status: conv.Unsupported, Category: conv.Auth, GapType: conv.ConverterGap, Reason: "Provider authentication has no converter mapping; this is not evidence of a protocol limitation", Note: true})
	}
	r.Auth = p.Connector.Auth.Type
}
func atrustAuth() pkgspec.Auth {
	return pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{
		Vars: pkgspec.OrderedExpressions{
			{Name: "ts", Expr: "string(unixSeconds(now))"}, {Name: "nonce", Expr: "uuid()"},
			{Name: "query", Expr: "input.query.map(k,k).sort().map(k, type(input.query[k]) == list ? input.query[k].filter(v,v != null).map(v,k + '=' + string(v)).join('&') : (input.query[k] == null ? '' : k + '=' + string(input.query[k]))).filter(s,s != '').join('&')"},
			{Name: "parts", Expr: "[vars.query, request.bodyText].filter(s,s != '')"},
		}, Headers: map[string]any{
			"X-Ca-Key": "${secret.app_id}", "X-Ca-Nonce": "${vars.nonce}", "X-Ca-TimeStamp": "${vars.ts}",
			"X-Ca-Sign": "${hmacSHA256Hex('appId=' + secret.app_id + '&appSecret=' + secret.app_secret + '&timestamp=' + vars.ts + '&nonce=' + vars.nonce, request.path + (vars.parts.size() > 0 ? '?' + vars.parts.join('&') : ''))}",
		},
	}}
}

func huaweiCredentials(p *pkgspec.Package) {
	props := p.Connector.Credentials["properties"].(map[string]any)
	delete(props, "token")
	for _, key := range []string{"ak", "sk"} {
		field := props[key].(map[string]any)
		delete(field, "default")
		field["minLength"] = 1
	}
	required := p.Connector.Credentials["required"].([]string)
	p.Connector.Credentials["required"] = append(required, "ak", "sk")
}
func authLimitation(r *conv.Report, kind, reason string) {
	r.Warnings = append(r.Warnings, reason)
	r.Entries = append(r.Entries, conv.Entry{Source: "authentication compatibility boundary", Status: conv.NeedsManual, Category: conv.Auth, GapType: kind, Reason: reason, Note: true})
}
