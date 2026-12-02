package pkgspec

// Validate the effective body as well as the template/operation declarations.
// Dynamic leaves are checked again after evaluation, before opening a socket.
func (v *validator) requestEncoding(file, path string, r Request) {
	if r.Body == nil {
		return
	}
	switch r.Encoding {
	case "", "json":
		return
	case "xml":
		if _, ok := r.Body.(string); !ok {
			v.issue(file, path+".body", "encoding", "XML body must be a string template")
		}
	case "text":
		switch body := r.Body.(type) {
		case string:
			return
		case map[string]any:
			if _, ok := body["$expr"]; ok && len(body) == 1 {
				return
			}
		}
		v.issue(file, path+".body", "encoding", "text body must be a string or string expression")
	case "form":
		switch body := r.Body.(type) {
		case map[string]any:
			return // Expressions and nested leaves are evaluated at runtime.
		case string:
			if len(body) > 3 && body[:2] == "${" && body[len(body)-1:] == "}" {
				return
			}
		}
		v.issue(file, path+".body", "encoding", "form body must be an object or object expression")
	default:
		v.issue(file, path+".encoding", "encoding", "unsupported request encoding")
	}
}
