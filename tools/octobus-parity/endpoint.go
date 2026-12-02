package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
)

// Endpoint shapes are explicit fixture facts; never infer a host field's type.
func referenceConfig(call Call, upstream string) (map[string]any, error) {
	if err := validateEndpointBindings(call); err != nil {
		return nil, err
	}
	u, err := url.Parse(upstream)
	if err != nil || u.Hostname() != "127.0.0.1" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, fmt.Errorf("reference upstream must be a local recorder")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || !permittedParityPort(port) {
		return nil, fmt.Errorf("reference upstream port is reserved or invalid")
	}
	config := copyMap(call.Config)
	if call.EndpointBindings != nil {
		for field, shape := range call.EndpointBindings {
			value, err := boundEndpoint(u, shape, config[field])
			if err != nil {
				return nil, err
			}
			config[field] = value
		}
		return config, nil
	}
	for _, key := range []string{"endpoint", "restBaseUrl", "baseUrl", "host", "base_url"} {
		if _, ok := config[key]; ok {
			config[key] = upstream
		}
	}
	switch call.EndpointFormat {
	case "":
	case "hostport":
		config["host"] = u.Host
	case "host-port":
		config["host"] = u.Hostname()
		config["port"] = float64(port)
	default:
		return nil, fmt.Errorf("unsupported reference endpoint format")
	}
	return config, nil
}

func validateEndpointBindings(call Call) error {
	if call.EndpointBindings != nil && call.EndpointFormat != "" {
		return fmt.Errorf("endpointBindings and legacy endpointFormat cannot be combined")
	}
	fieldName := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)
	for field, shape := range call.EndpointBindings {
		if !fieldName.MatchString(field) || (shape != "url" && shape != "url-keep-path" && shape != "host" && shape != "hostport") {
			return fmt.Errorf("endpointBindings require flat field names and url, url-keep-path, host or hostport shapes")
		}
	}
	return nil
}

func boundEndpoint(upstream *url.URL, shape string, original any) (string, error) {
	if shape != "url-keep-path" {
		return endpointValue(upstream, shape), nil
	}
	text, ok := original.(string)
	u, err := url.Parse(text)
	if !ok || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return "", fmt.Errorf("url-keep-path requires an absolute HTTP URL without credentials or fragment")
	}
	u.Scheme, u.Host = upstream.Scheme, upstream.Host
	return u.String(), nil
}

func endpointValue(u *url.URL, shape string) string {
	switch shape {
	case "host":
		return u.Hostname()
	case "hostport":
		return u.Host
	default:
		return u.String()
	}
}

func permittedParityPort(port int) bool {
	return port >= 1024 && port <= 65535 && (port < 8080 || port > 8083)
}
