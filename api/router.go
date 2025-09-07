package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/milito-78/wallet_challenge/api/handlers"
	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/milito-78/wallet_challenge/docs"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo-contrib/echoprometheus"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
	"github.com/prometheus/client_golang/prometheus"
)

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	return cv.validator.Struct(i)
}

type Router struct {
	cfg     configs.Config
	echo    *echo.Echo
	handler *handlers.Handler
	logger  *slog.Logger
	server  *http.Server
}

func NewRouter(ctx context.Context, cfg configs.Config, handler *handlers.Handler) *Router {
	r := &Router{
		cfg:     cfg,
		logger:  pkg.GetLoggerFromContext(ctx),
		handler: handler,
	}

	server := echo.New()
	setupSLogForServer(ctx, server)

	server.Use(echoprometheus.NewMiddlewareWithConfig(echoprometheus.MiddlewareConfig{
		Namespace: cfg.App.Name,
		Skipper: func(c echo.Context) bool {
			return strings.HasPrefix(c.Path(), "/metrics") || strings.HasPrefix(c.Path(), "/health")
		},
		Registerer: prometheus.DefaultRegisterer,
	}))

	server.Use(middleware.TimeoutWithConfig(middleware.TimeoutConfig{
		Skipper: middleware.DefaultSkipper,
		Timeout: 10 * time.Second,
	}))
	server.Use(middleware.RecoverWithConfig(middleware.RecoverConfig{
		LogLevel: log.ERROR,
	}))
	server.Use(middleware.CORS())
	server.Use(middleware.Gzip())
	server.Validator = &CustomValidator{validator: validator.New()}

	r.echo = server

	// Configure Swagger info at runtime to avoid doc.json resolution issues
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%s", cfg.Http.Host, cfg.Http.Port)
	docs.SwaggerInfo.Schemes = []string{"http"}
	r.httpRoutes()

	return r
}

func (r *Router) Serve(ctx context.Context) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "Router@Serve")

	r.logRoutes(ctx)
	addr := fmt.Sprintf("%s:%s", r.cfg.Http.Host, r.cfg.Http.Port)
	r.server = &http.Server{
		Addr:    addr,
		Handler: r.echo,
	}

	if err := r.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("Error during run http server", "error", err)
		return
	}
	logger.DebugContext(ctx, "running http server", "addr", addr)
}

func (r *Router) ShutDown(ctx context.Context) error {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "Router@ShutDown")

	logger.Info("Shutting down http server")
	if err := r.server.Shutdown(ctx); err != nil {
		logger.Error("Error during shutdown http server", "error", err)
		return err
	}
	log.Info("Http server shuts down successfully")
	return nil
}

func (r *Router) logRoutes(ctx context.Context) {
	logger := pkg.GetLoggerFromContext(ctx)

	routes := r.echo.Routes()
	for i, route := range routes {
		logger.DebugContext(ctx, fmt.Sprintf("[ROUTES] #%d %s : %s -> %s", i, route.Method, route.Path, route.Name))
	}
}
