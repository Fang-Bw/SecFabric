package restful

import (
	"context"
	"net/http"
	"sync"

	"github.com/JimWen/secfabric/internal/app/restful/internal/config"
	"github.com/JimWen/secfabric/internal/app/restful/internal/handler"
	"github.com/JimWen/secfabric/internal/app/restful/internal/httpio"
	"github.com/JimWen/secfabric/internal/app/restful/internal/middleware"
	"github.com/JimWen/secfabric/internal/app/restful/internal/svc"
	"github.com/JimWen/secfabric/internal/datakind"
	"github.com/JimWen/secfabric/internal/webui"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/chain"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/router"
	"gorm.io/gorm"
)

type Config = config.Config

func DefaultConfig() Config                  { return config.Default() }
func LoadConfig(path string) (Config, error) { return config.Load(path) }

type Application struct {
	Server    *rest.Server
	Handler   http.Handler
	Services  *svc.ServiceContext
	cancel    context.CancelFunc
	workers   sync.WaitGroup
	closeOnce sync.Once
}

// New uses the same generated route set and guard-wrapped router for both the
// live go-zero server and HTTP tests. No framework middleware logs request bodies.
func New(c Config, db *gorm.DB) (*Application, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.DevServer.Enabled = false
	// go-zero builds a separate logging chain for the not-found/SPA fallback;
	// replacing the registered route chain alone does not protect credentials.
	c.Middlewares.Log = false
	ctx, err := svc.NewServiceContext(c, db)
	if err != nil {
		return nil, err
	}
	guard, err := middleware.NewConfigured(ctx.Auth, c.Security.TrustedProxies, c.Security.OAPIRatePerMinute)
	if err != nil {
		return nil, err
	}
	live := newRouter(guard)
	server, err := rest.NewServer(c.RestConf, rest.WithChain(chain.New(middleware.Gzip)), rest.WithRouter(live), rest.WithNotFoundHandler(notFound()), rest.WithNotAllowedHandler(notAllowed()))
	if err != nil {
		return nil, err
	}
	handler.RegisterHandlers(server, ctx)
	handler.RegisterCustomRoutes(server, ctx)
	testRouter := newRouter(guard)
	for _, route := range server.Routes() {
		if err := testRouter.Handle(route.Method, route.Path, route.Handler); err != nil {
			return nil, err
		}
	}
	return &Application{Server: server, Handler: testRouter, Services: ctx}, nil
}

type guardedRouter struct {
	httpx.Router
	guard *middleware.Guard
}

func newRouter(guard *middleware.Guard) *guardedRouter {
	r := router.NewRouter()
	r.SetNotFoundHandler(notFound())
	r.SetNotAllowedHandler(notAllowed())
	return &guardedRouter{r, guard}
}
func (r *guardedRouter) Handle(method, path string, h http.Handler) error {
	return r.Router.Handle(method, path, r.guard.ForRoute(method, path, h))
}
func (r *guardedRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.guard.Base(r.Router).ServeHTTP(w, req)
}
func notFound() http.Handler {
	spa := handler.StaticHandler(webui.Handler())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if spa(w, r) {
			return
		}
		httpio.Error(r.Context(), w, httpio.StatusError(404, "SF_NOT_FOUND", "Resource not found"))
	})
}
func notAllowed() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpio.Error(r.Context(), w, httpio.StatusError(405, "SF_METHOD_NOT_ALLOWED", "Method not allowed"))
	})
}

func (a *Application) StartBackground(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	a.cancel = cancel
	a.workers.Add(4)
	go func() { defer a.workers.Done(); a.Services.Health.Run(ctx) }()
	go func() { defer a.workers.Done(); a.Services.Changes.Run(ctx) }()
	go func() { defer a.workers.Done(); a.Services.Dispatch.Run(ctx) }()
	go func() { defer a.workers.Done(); a.Services.Notifications.Run(ctx) }()
	if a.Services.XDRMetadata != nil {
		a.workers.Add(1)
		go func() { defer a.workers.Done(); a.Services.XDRMetadata.Run(ctx) }()
	}
}
func (a *Application) Close() {
	a.closeOnce.Do(func() {
		if a.cancel != nil {
			a.cancel()
		}
		a.workers.Wait()
		if a.Services.XDRMetadata != nil {
			datakind.ClearActiveProvider(a.Services.XDRMetadata)
			_ = a.Services.XDRMetadata.Close()
		}
		a.Services.Executor.Close()
		a.Server.Stop()
	})
}
