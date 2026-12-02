package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/JimWen/secfabric/internal/app/restful/internal/httpio"
	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/auth"
	"github.com/JimWen/secfabric/internal/webui"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// StaticHandler provides the non-JSON SPA fallback. API and health misses remain
// JSON errors; missing asset files never fall back to the application document.
func StaticHandler(spa http.Handler) func(http.ResponseWriter, *http.Request) bool {
	return func(w http.ResponseWriter, r *http.Request) bool {
		if (r.Method != http.MethodGet && r.Method != http.MethodHead) || webui.Reserved(r.URL.Path) {
			return false
		}
		spa.ServeHTTP(w, r)
		return true
	}
}

// RegisterCustomRoutes contains non-JSON routes; every entry is still guarded
// through the same router and explicitly listed in rbac/routes.go.
func RegisterCustomRoutes(server *rest.Server, ctx *svc.ServiceContext) {
	server.AddRoute(rest.Route{Method: http.MethodGet, Path: "/api/v1/data/searches/:id/export", Handler: exportData(ctx)})
	server.AddRoute(rest.Route{Method: http.MethodPost, Path: "/api/v1/packages/import", Handler: importPackage(ctx)})
}
func importPackage(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source, cleanup, err := uploadedPackage(r)
		if err != nil {
			httpio.Error(r.Context(), w, err)
			return
		}
		defer cleanup()
		result, err := ctx.Registry.Import(r.Context(), source)
		if err != nil {
			var safe *auth.Error
			if errors.As(err, &safe) {
				copy := *safe
				copy.Details = map[string]any{"validation": result.Validation, "tests": result.Tests, "testsRun": result.TestsRun}
				err = &copy
			}
			httpio.Error(r.Context(), w, err)
			return
		}
		httpio.JSON(w, result)
	}
}
func uploadedPackage(r *http.Request) (string, func(), error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return "", nil, httpio.StatusError(415, "SF_UNSUPPORTED_MEDIA_TYPE", "Expected multipart/form-data")
	}
	part, err := reader.NextPart()
	if err != nil {
		return "", nil, uploadError(err)
	}
	defer part.Close()
	if part.FormName() != "file" || !strings.HasSuffix(strings.ToLower(part.FileName()), ".sfpkg") {
		return "", nil, auth.Invalid("Upload one .sfpkg file in the file field")
	}
	dir, err := os.MkdirTemp("", "secfabric-upload-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	destination := filepath.Join(dir, "package.sfpkg")
	file, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	_, err = io.Copy(file, part)
	closeErr := file.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		cleanup()
		return "", nil, uploadError(err)
	}
	if _, err = reader.NextPart(); err != io.EOF {
		cleanup()
		return "", nil, uploadError(err)
	}
	return destination, cleanup, nil
}
func uploadError(err error) error {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return httpio.StatusError(413, "SF_REQUEST_TOO_LARGE", "Package upload exceeds 20 MiB")
	}
	return auth.Invalid("Invalid multipart package upload")
}

func exportData(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var columns []string
		if q.Get("columns") != "" {
			columns = strings.Split(q.Get("columns"), ",")
		}
		out, err := ctx.DataQuery.Export(r.Context(), pathvar.Vars(r)["id"], q.Get("format"), columns)
		if err != nil {
			httpio.Error(r.Context(), w, err)
			return
		}
		w.Header().Set("Content-Type", out.ContentType)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", out.Filename))
		w.Header().Set("X-Export-Truncated", fmt.Sprint(out.Truncated))
		basis, _ := json.Marshal(out.Basis)
		w.Header().Set("X-Data-Basis", string(basis))
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(out.Body)
	}
}
