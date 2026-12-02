package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"time"
)

type apiClient struct {
	origin string
	http   *http.Client
}

func newClient(origin string) (*apiClient, error) {
	u, err := url.Parse(origin)
	if err != nil {
		return nil, err
	}
	port, _ := strconv.Atoi(u.Port())
	if u.Scheme != "http" || u.Hostname() != "127.0.0.1" || port < 1024 || port > 65535 || port >= 8080 && port <= 8083 || u.User != nil || u.Path != "" {
		return nil, fmt.Errorf("acceptance requires an owned random loopback origin")
	}
	jar, _ := cookiejar.New(nil)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &apiClient{origin, &http.Client{Timeout: 90 * time.Second, Jar: jar, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func (c *apiClient) call(ctx context.Context, method, path string, input, output any) error {
	if input == nil {
		input = map[string]any{}
	}
	b, err := requestJSON(input)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, c.origin+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: transport failure", method, path)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<20))
	if err != nil {
		return fmt.Errorf("%s %s: response read failed", method, path)
	}
	if response.StatusCode != 200 {
		var failure struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(body, &failure)
		return fmt.Errorf("%s %s: HTTP %d %s", method, path, response.StatusCode, failure.Code)
	}
	if output == nil {
		return nil
	}
	if err := json.Unmarshal(body, output); err != nil {
		return fmt.Errorf("%s %s: invalid JSON", method, path)
	}
	return nil
}

// Internal query structs do not use omitempty. The JSON REST contract requires
// absent optional values, never explicit null arrays, maps or objects.
func requestJSON(input any) ([]byte, error) {
	b, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	var object map[string]any
	if err = json.Unmarshal(b, &object); err != nil {
		return nil, err
	}
	omitNulls(object)
	return json.Marshal(object)
}
func omitNulls(object map[string]any) {
	for key, value := range object {
		if value == nil {
			delete(object, key)
			continue
		}
		if child, ok := value.(map[string]any); ok {
			omitNulls(child)
		}
	}
}
