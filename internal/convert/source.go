package convert

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

const MaxSourceBytes int64 = 20 * 1024 * 1024

// ReadSource reads one explicitly selected source; all HTTP errors omit URLs,
// headers and bodies because source URLs and authorization can contain secrets.
func ReadSource(ctx context.Context, src Source) ([]byte, error) {
	if len(src.Data) > 0 {
		if int64(len(src.Data)) > MaxSourceBytes {
			return nil, fmt.Errorf("source exceeds size limit")
		}
		return src.Data, nil
	}
	if src.URL != "" {
		return fetchSource(ctx, src)
	}
	if src.Path == "" {
		return nil, fmt.Errorf("source path, URL or data is required")
	}
	f, err := os.Open(src.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readBounded(f)
}

func fetchSource(ctx context.Context, src Source) ([]byte, error) {
	u, err := url.Parse(src.URL)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("source URL must be HTTP(S) without user information")
	}
	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return fmt.Errorf("source redirects are not allowed")
	}}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid source request")
	}
	if src.Token != "" {
		request.Header.Set("Authorization", "Bearer "+src.Token)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("source HTTP request failed")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("source HTTP status %d", response.StatusCode)
	}
	return readBounded(response.Body)
}

func readBounded(reader io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, MaxSourceBytes+1))
	if err != nil {
		return nil, fmt.Errorf("source read failed")
	}
	if int64(len(data)) > MaxSourceBytes {
		return nil, fmt.Errorf("source exceeds size limit")
	}
	return data, nil
}

func SourceRef(src Source) string {
	if src.Path != "" {
		return src.Path
	}
	if src.URL != "" {
		u, err := url.Parse(src.URL)
		if err == nil {
			u.User = nil
			u.RawQuery = ""
			u.Fragment = ""
			return u.String()
		}
	}
	return "inline OpenAPI document"
}
