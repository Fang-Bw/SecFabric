package flocks

import "github.com/JimWen/secfabric/internal/pkgspec"

// HuaweiAuth follows the pinned handler's signer, including its derived key,
// fixed signed-header set, and unchanged URI (no implicit trailing slash).
func HuaweiAuth() pkgspec.Auth {
	return pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{
		Vars: pkgspec.OrderedExpressions{
			{Name: "sdkDate", Expr: "utcFormat(now, '%Y%m%dT%H%M%SZ')"},
			{Name: "date", Expr: "utcFormat(now, '%Y%m%d')"},
			{Name: "signedHeaders", Expr: "'content-type;host;x-sdk-date'"},
			{Name: "canonicalHeaders", Expr: "'content-type:application/json;charset=utf8\\nhost:' + request.host + '\\nx-sdk-date:' + vars.sdkDate + '\\n'"},
			{Name: "canonical", Expr: "[request.method.upperAscii(), request.path == '' ? '/' : request.path, request.query, vars.canonicalHeaders, vars.signedHeaders, sha256Hex(request.bodyText)].join('\\n')"},
			{Name: "scope", Expr: "vars.date + '/waf/sdk_request'"},
			{Name: "stringToSign", Expr: "['SDK-HMAC-SHA256', vars.sdkDate, vars.scope, sha256Hex(vars.canonical)].join('\\n')"},
			// base64Decode preserves arbitrary digest bytes in the process-local
			// CEL string. These values are never serialized into the package/wire.
			{Name: "dateKey", Expr: "base64Decode(hmacSHA256Base64('SDK' + secret.sk, vars.date))"},
			{Name: "serviceKey", Expr: "base64Decode(hmacSHA256Base64(vars.dateKey, 'waf'))"},
			{Name: "requestKey", Expr: "base64Decode(hmacSHA256Base64(vars.serviceKey, 'sdk_request'))"},
			{Name: "signingKey", Expr: "base64Decode(hmacSHA256Base64(vars.requestKey, 'sdk_signing'))"},
		},
		Headers: map[string]any{
			"Content-Type": "application/json;charset=utf8", "X-Sdk-Date": "${vars.sdkDate}",
			"Authorization": "${'SDK-HMAC-SHA256 Access=' + secret.ak + ', SignedHeaders=' + vars.signedHeaders + ', Signature=' + hmacSHA256Hex(vars.signingKey, vars.stringToSign)}",
		},
	}}
}

// OneSIGAuth preserves the older firmware's plaintext login distinction. Both
// versions use cookies; only D20260321 encrypts the login password with RSA.
func OneSIGAuth(legacy bool) pkgspec.Auth {
	cookie := oneSIGCookieExpression()
	captcha := pkgspec.Login{Request: oneSIGLoginRequest("GET", "/v3/captcha", nil),
		Success: oneSIGCaptchaSuccess(),
		Extract: map[string]string{"cookie": cookie}}
	before := []pkgspec.Login{captcha}
	password := "${secret.password}"
	if !legacy {
		before = append(before, pkgspec.Login{Request: oneSIGLoginRequest("GET", "/v3/pubkey", nil),
			Success: httpSuccess + " && has(resp.body.data) && has(resp.body.data.pubkey) && type(resp.body.data.pubkey) == string && resp.body.data.pubkey.trim() != ''",
			Extract: map[string]string{"pubkey": "resp.body.data.pubkey", "cookie": cookie}})
		password = "${rsaOAEPEncryptBase64(auth.pubkey, secret.password, default(config.oaep_hash, 'sha256'))}"
	}
	login := pkgspec.Login{Request: oneSIGLoginRequest("POST", "/v3/login", map[string]any{"username": "${config.username}", "password": password}),
		Success: httpSuccess + " && has(resp.body.responseCode) && resp.body.responseCode == 0 && (" + cookie + ") != ''",
		Extract: map[string]string{"cookie": cookie}}
	logout := oneSIGLoginRequest("POST", "/v3/logout", map[string]any{})
	return pkgspec.Auth{Type: "session", Session: pkgspec.SessionAuth{
		Before: before, Login: login, Apply: pkgspec.Apply{Headers: map[string]any{"Cookie": "${auth.cookie}"}},
		TTL: "20m", ReloginWhen: "resp.status in [401,403] || (type(resp.body) == map && has(resp.body.responseCode) && resp.body.responseCode in [1019,1020,1021,1022])", Logout: &logout,
	}}
}

// The upstream defaults a missing data object to an empty map and uses Python
// truthiness for challenge flags. A present non-map data value is malformed.
func oneSIGCaptchaSuccess() string {
	allowed := "type(resp.body.data) == map"
	for _, flag := range []string{"enableCaptcha", "enableTotp"} {
		field := "resp.body.data." + flag
		allowed += " && (!has(" + field + ") || !(" + pythonTruthy(field) + "))"
	}
	return httpSuccess + " && (type(resp.body) != map || !has(resp.body.data) || (" + allowed + "))"
}

func oneSIGLoginRequest(method, path string, body any) pkgspec.Request {
	return pkgspec.Request{Method: method, Path: path, Query: map[string]any{"lang": "zh"},
		Headers: map[string]any{"Cookie": "${default(auth.cookie, '')}"}, Body: body}
}

// Keep preflight cookies and replace any cookie name set by the newer response.
// An Expires date's comma creates a segment without '=', which is discarded.
func oneSIGCookieExpression() string {
	fresh := "('set-cookie' in resp.headers ? resp.headers['set-cookie'].split(',').map(c, c.split(';')[0].trim()).filter(c, c.contains('=')) : [])"
	previous := "default(auth.cookie, '').split('; ').filter(c, c != '' && !(c.split('=')[0] in " + fresh + ".map(n, n.split('=')[0])))"
	return "(" + previous + " + " + fresh + ").join('; ')"
}
