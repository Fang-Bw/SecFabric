package pkgspec

// Merge applies top-level operation field overrides, including an explicitly
// null body or empty map. The returned operation does not mutate the package.
func Merge(c Connector, o Operation) Operation {
	t, ok := c.Templates[o.Request.Template]
	if !ok {
		return o
	}
	r := o.Request
	base := t.Request
	if r.Present["encoding"] || r.Encoding != "" {
		base.Encoding = r.Encoding
	}
	if r.Present["method"] || r.Method != "" {
		base.Method = r.Method
	}
	if r.Present["path"] || r.Path != "" {
		base.Path = r.Path
	}
	if r.Present["query"] || r.Query != nil {
		base.Query = r.Query
	}
	if r.Present["headers"] || r.Headers != nil {
		base.Headers = r.Headers
	}
	if r.Present["optionalHeaders"] || r.OptionalHeaders != nil {
		base.OptionalHeaders = r.OptionalHeaders
	}
	if r.Present["body"] || r.Body != nil {
		base.Body = r.Body
	}
	base.Params = r.Params
	base.Template = r.Template
	o.Request = base
	response := t.Response
	if o.Response.Success != "" {
		response.Success = o.Response.Success
	}
	if o.Response.Data != "" {
		response.Data = o.Response.Data
	}
	if o.Response.Items != "" {
		response.Items = o.Response.Items
	}
	if o.Response.Total != "" {
		response.Total = o.Response.Total
	}
	if o.Response.Error != nil {
		response.Error = o.Response.Error
	}
	if o.Response.Decrypt != nil {
		response.Decrypt = o.Response.Decrypt
	}
	o.Response = response
	return o
}
