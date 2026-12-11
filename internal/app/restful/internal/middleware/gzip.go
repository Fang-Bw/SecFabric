package middleware

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"io"
	"net"
	"net/http"
	"strings"
)

const gzipMinBytes = 512

// Gzip 为可压缩的 JSON/文本等响应提供透明 gzip 压缩，降低大体积检索响应与静态资源的传输开销。
func Gzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead ||
			r.Header.Get("Range") != "" ||
			!acceptsGzip(r.Header.Get("Accept-Encoding")) {
			next.ServeHTTP(w, r)
			return
		}
		// Ensure caches separate compressed and plain variants.
		w.Header().Add("Vary", "Accept-Encoding")
		gw := &gzipResponseWriter{ResponseWriter: w}
		defer gw.Close()
		next.ServeHTTP(gw, r)
	})
}

func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(strings.ToLower(part))
		name, _, _ := strings.Cut(part, ";")
		if strings.TrimSpace(name) == "gzip" && !strings.Contains(part, "q=0") {
			return true
		}
	}
	return false
}

func compressibleContentType(ct string) bool {
	if ct == "" {
		return true
	}
	media, _, _ := strings.Cut(strings.ToLower(ct), ";")
	media = strings.TrimSpace(media)
	if media == "text/event-stream" {
		return false
	}
	if strings.HasPrefix(media, "text/") {
		return true
	}
	switch media {
	case "application/json", "application/javascript", "text/javascript", "application/xml", "image/svg+xml":
		return true
	default:
		return strings.HasSuffix(media, "+json") || strings.HasSuffix(media, "+xml")
	}
}

type gzipResponseWriter struct {
	http.ResponseWriter
	buf         bytes.Buffer
	gz          *gzip.Writer
	statusCode  int
	wroteHeader bool
	decided     bool
	compress    bool
}

func (g *gzipResponseWriter) Unwrap() http.ResponseWriter {
	return g.ResponseWriter
}

func (g *gzipResponseWriter) WriteHeader(statusCode int) {
	if g.wroteHeader {
		return
	}
	g.statusCode = statusCode
	g.wroteHeader = true
	if statusCode == http.StatusNoContent || statusCode == http.StatusNotModified || statusCode < 200 {
		g.decided = true
		g.compress = false
		g.ResponseWriter.WriteHeader(statusCode)
		return
	}
	if g.Header().Get("Content-Encoding") != "" || !compressibleContentType(g.Header().Get("Content-Type")) {
		g.decided = true
		g.compress = false
		g.ResponseWriter.WriteHeader(statusCode)
	}
}

func (g *gzipResponseWriter) Write(p []byte) (int, error) {
	if !g.wroteHeader {
		g.WriteHeader(http.StatusOK)
	}
	if g.decided {
		if g.compress {
			return g.gz.Write(p)
		}
		return g.ResponseWriter.Write(p)
	}
	// 先缓冲小包，低于阈值时直接明文写出以避免小响应额外 header 开销。
	g.buf.Write(p)
	if g.buf.Len() < gzipMinBytes {
		return len(p), nil
	}
	if err := g.startGzip(); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (g *gzipResponseWriter) startGzip() error {
	if g.decided {
		return nil
	}
	g.decided = true
	if g.Header().Get("Content-Encoding") != "" || !compressibleContentType(g.Header().Get("Content-Type")) {
		g.compress = false
		status := g.statusCode
		if status == 0 {
			status = http.StatusOK
		}
		g.ResponseWriter.WriteHeader(status)
		_, err := g.ResponseWriter.Write(g.buf.Bytes())
		g.buf.Reset()
		return err
	}
	g.compress = true
	g.Header().Set("Content-Encoding", "gzip")
	g.Header().Del("Content-Length")
	status := g.statusCode
	if status == 0 {
		status = http.StatusOK
	}
	g.ResponseWriter.WriteHeader(status)
	g.gz = gzip.NewWriter(g.ResponseWriter)
	if g.buf.Len() > 0 {
		_, err := g.gz.Write(g.buf.Bytes())
		g.buf.Reset()
		return err
	}
	return nil
}

func (g *gzipResponseWriter) Flush() {
	if !g.decided {
		if g.Header().Get("Content-Type") == "text/event-stream" || g.buf.Len() == 0 {
			g.decided = true
			g.compress = false
			if g.wroteHeader {
				status := g.statusCode
				if status == 0 {
					status = http.StatusOK
				}
				g.ResponseWriter.WriteHeader(status)
			}
			if g.buf.Len() > 0 {
				_, _ = g.ResponseWriter.Write(g.buf.Bytes())
				g.buf.Reset()
			}
		} else {
			_ = g.startGzip()
		}
	}
	if g.gz != nil {
		_ = g.gz.Flush()
	}
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (g *gzipResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := g.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, http.ErrNotSupported
}

func (g *gzipResponseWriter) Close() error {
	if !g.decided && g.wroteHeader {
		g.decided = true
		g.compress = false
		status := g.statusCode
		if status == 0 {
			status = http.StatusOK
		}
		g.ResponseWriter.WriteHeader(status)
		if g.buf.Len() > 0 {
			_, err := g.ResponseWriter.Write(g.buf.Bytes())
			g.buf.Reset()
			return err
		}
		return nil
	}
	if g.gz != nil {
		err := g.gz.Close()
		g.gz = nil
		return err
	}
	if g.buf.Len() > 0 {
		_, err := io.Copy(g.ResponseWriter, &g.buf)
		g.buf.Reset()
		return err
	}
	return nil
}
