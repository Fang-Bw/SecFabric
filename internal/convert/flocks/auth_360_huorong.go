package flocks

import "github.com/JimWen/secfabric/internal/pkgspec"

func fw360Auth() pkgspec.Auth {
	message := "''"
	for _, field := range []string{"error", "msg", "message"} {
		value := "resp.body." + field
		message = "has(" + value + ") && " + pythonTruthy(value) + " ? " + pythonMessage(value) + " : (" + message + ")"
	}
	return pkgspec.Auth{Type: "session", Session: pkgspec.SessionAuth{
		Login: pkgspec.Login{Request: pkgspec.Request{Method: "POST", Path: "/login", Body: map[string]any{"user": "${secret.username}", "pwd": "${secret.password}"}}, Success: "resp.status == 200 && type(resp.body) == map && has(resp.body.result) && resp.body.result == true && has(resp.body.authorization) && type(resp.body.authorization) in [string,int,double,bool] && " + pythonTruthy("resp.body.authorization"), Extract: map[string]string{"token": pythonScalar("resp.body.authorization")}},
		Apply: pkgspec.Apply{Headers: map[string]any{"Authorization": "${auth.token}"}}, TTL: "20m",
		ReloginWhen: "resp.status < 200 || resp.status >= 300 || (type(resp.body) == map && ((has(resp.body.code) && resp.body.code in [401,'401']) || [" + message + "].exists(m, m.lowerAscii().contains('authorization') || m.lowerAscii().contains('token'))))",
	}}
}

func waf360Auth() pkgspec.Auth {
	session := "resp.body.result[0]"
	success := httpSuccess + " && has(resp.body.success) && resp.body.success == true && has(resp.body.result) && type(resp.body.result) == list && resp.body.result.size() > 0 && ['token','fromrootvsys','role','vsysId'].all(k,k in " + session + " && " + session + "[k] != null && " + session + "[k] != '')"
	extract := map[string]string{}
	for _, k := range []string{"token", "fromrootvsys", "role", "vsysId"} {
		extract[k] = session + "." + k
	}
	extract["platform"] = "has(" + session + ".platform) ? " + session + ".platform : null"
	return pkgspec.Auth{Type: "session", Session: pkgspec.SessionAuth{
		Login: pkgspec.Login{Request: pkgspec.Request{Method: "POST", Path: "/rest/api/login", Body: map[string]any{"lang": "zh_CN", "username": "${base64Encode(secret.username)}", "password": "${base64Encode(secret.password)}"}}, Success: success, Extract: extract},
		Apply: pkgspec.Apply{Headers: map[string]any{"Cookie": waf360Cookie()}}, TTL: "20m",
		ReloginWhen: "type(resp.body) == map && has(resp.body.exception) && type(resp.body.exception) == map && ((has(resp.body.exception.code) && resp.body.exception.code in [400000005,'400000005','loginError_1002']) || (has(resp.body.exception.message) && resp.body.exception.message != null && " + pythonMessage("resp.body.exception.message") + ".lowerAscii().contains('invalid login')))",
		Logout:      &pkgspec.Request{Method: "DELETE", Path: "/rest/api/login", Body: map[string]any{"username": "${secret.username}", "protocol": "${config.base_url.startsWith('https:') ? 'https' : 'http'}", "token": "${auth.token}", "role": "${auth.role}"}},
	}}
}

func huorongAuth() pkgspec.Auth {
	return pkgspec.Auth{Type: "sign", Sign: pkgspec.SignAuth{Vars: pkgspec.OrderedExpressions{
		{Name: "expires", Expr: "string(unixSeconds(now) + 3600)"},
		{Name: "resource", Expr: "request.path.startsWith('/') ? request.path.substring(1) : request.path"},
		{Name: "preimage", Expr: "[secret.secret_id,vars.expires,request.method,md5Base64(request.bodyText),vars.resource].join('\\n')"},
	}, Headers: map[string]any{"Authorization": "${'HRESS' + secret.secret_id + ':' + vars.expires + ':' + urlQueryEscape(hmacSHA1Base64(secret.secret_key,vars.preimage)).replace('%2F','/')}"}}}
}

// Python f-string rendering for the scalar fields returned by the WAF login.
// Keep the extracted JSON types for logout; only the Cookie serializes them.
func pythonScalar(value string) string {
	return "(type(" + value + ") == bool ? (" + value + " ? 'True' : 'False') : string(" + value + "))"
}
func waf360Cookie() string {
	cookie := "'username=' + secret.username"
	for _, key := range []string{"token", "fromrootvsys", "role", "vsysId"} {
		cookie += " + '; " + key + "=' + " + pythonScalar("auth."+key)
	}
	cookie += " + (auth.platform == null || auth.platform == '' || auth.platform == false || auth.platform == 0 ? '' : '; platform=' + " + pythonScalar("auth.platform") + ")"
	return "${" + cookie + "}"
}

func pythonTruthy(value string) string {
	return "!(" + value + " == null || " + value + " == false || " + value + " == 0 || " + value + " == '' || (type(" + value + ") in [list,map] && " + value + ".size() == 0))"
}
func pythonMessage(value string) string {
	return "(type(" + value + ") in [list,map] ? jsonCompact(" + value + ") : " + pythonScalar(value) + ")"
}
