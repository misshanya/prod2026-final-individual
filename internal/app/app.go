package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"prod3-2026/internal/engine"
	"prod3-2026/internal/guardrail"
	"prod3-2026/internal/jwt"
	"prod3-2026/internal/metrics"
	"prod3-2026/internal/models"
	"prod3-2026/internal/repository"
	"prod3-2026/internal/service/readiness"
	"prod3-2026/internal/transport/http/v1/decision"
	"strings"
	"time"

	"prod3-2026/internal/errorz"
	v1 "prod3-2026/internal/transport/http/v1"
	swaggerui "prod3-2026/pkg/swagger-ui"

	"prod3-2026/internal/config"
	"prod3-2026/internal/db"
	"prod3-2026/internal/transport/http/compositor"

	"github.com/labstack/echo-contrib/echoprometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/jackc/pgx/v5/pgxpool"

	usersrepo "prod3-2026/internal/repository/users"
	usersservice "prod3-2026/internal/service/users"
	usershandler "prod3-2026/internal/transport/http/v1/users"

	flagsrepo "prod3-2026/internal/repository/flags"
	flagsservice "prod3-2026/internal/service/flags"
	flagshandler "prod3-2026/internal/transport/http/v1/flags"

	experimentsrepo "prod3-2026/internal/repository/experiments"
	experimentsservice "prod3-2026/internal/service/experiments"
	experimentshandler "prod3-2026/internal/transport/http/v1/experiments"

	eventsrepo "prod3-2026/internal/repository/events"
	eventsservice "prod3-2026/internal/service/events"
	eventshandler "prod3-2026/internal/transport/http/v1/events"

	metricsrepo "prod3-2026/internal/repository/metrics"
	metricsservice "prod3-2026/internal/service/metrics"
	metricshandler "prod3-2026/internal/transport/http/v1/metrics"

	guardrailsrepo "prod3-2026/internal/repository/guardrails"
	guardrailsservice "prod3-2026/internal/service/guardrails"
	guardrailshandler "prod3-2026/internal/transport/http/v1/guardrails"

	notificationsrepo "prod3-2026/internal/repository/notifications"
	notificationsservice "prod3-2026/internal/service/notifications"
	notificationshandler "prod3-2026/internal/transport/http/v1/notifications"

	learningsrepo "prod3-2026/internal/repository/learnings"
	learningsservice "prod3-2026/internal/service/learnings"
	learningshandler "prod3-2026/internal/transport/http/v1/learnings"

	mymiddleware "prod3-2026/internal/transport/http/middleware"
)

type App struct {
	cfg                 *config.Config
	l                   *slog.Logger
	e                   *echo.Echo
	dbPool              *pgxpool.Pool
	decisionEngine      *engine.Engine
	guardrailWorker     *guardrail.Worker
	notificationService *notificationsservice.Service
}

// New creates and initializes a new instance of App
func New(ctx context.Context, cfg *config.Config, l *slog.Logger) (*App, error) {
	a := &App{
		cfg: cfg,
		l:   l,
	}

	if err := a.initDB(ctx); err != nil {
		return nil, err
	}

	if err := a.migrateDB(); err != nil {
		return nil, err
	}

	if err := a.initEcho(); err != nil {
		return nil, err
	}

	transactor := repository.NewTransactor(a.dbPool)

	m := metrics.New()

	jwtManager := jwt.NewManager(a.cfg.JWT.Secret, time.Hour)

	usersRepo := usersrepo.New(a.dbPool)
	usersService := usersservice.New(usersRepo, jwtManager)
	usersHandler := usershandler.New(usersService)

	flagsRepo := flagsrepo.New(a.dbPool)
	flagsService := flagsservice.New(flagsRepo)
	flagsHandler := flagshandler.New(flagsService)

	notificationsRepo := notificationsrepo.New(a.dbPool)
	notificationsService := notificationsservice.New(notificationsRepo)
	a.notificationService = notificationsService
	notificationsHandler := notificationshandler.New(notificationsService)

	learningsRepo := learningsrepo.New(a.dbPool)
	learningsService := learningsservice.New(learningsRepo)
	learningsHandler := learningshandler.New(learningsService)

	experimentsRepo := experimentsrepo.New(a.dbPool)
	experimentsService := experimentsservice.New(experimentsRepo, usersService, flagsService, notificationsService, learningsService, transactor)
	experimentsHandler := experimentshandler.New(experimentsService)

	decisionEngine := engine.New(experimentsRepo, m)
	a.decisionEngine = decisionEngine
	decisionHandler := decision.New(decisionEngine, jwtManager)

	eventsRepo := eventsrepo.New(a.dbPool)
	eventsService := eventsservice.New(eventsRepo)
	eventsHandler := eventshandler.New(eventsService, jwtManager)

	metricsRepo := metricsrepo.New(a.dbPool)
	metricsService := metricsservice.New(metricsRepo)
	metricsHandler := metricshandler.New(metricsService)

	guardrailsRepo := guardrailsrepo.New(a.dbPool)
	guardrailsService := guardrailsservice.New(guardrailsRepo)
	guardrailsHandler := guardrailshandler.New(guardrailsService)

	a.guardrailWorker = guardrail.NewWorker(guardrailsRepo, experimentsRepo, notificationsService, transactor, a.cfg.Pollers.GuardrailWorkerInterval)

	readinessService := readiness.New(a.dbPool, decisionEngine)

	comp := compositor.New(
		usersHandler,
		flagsHandler,
		experimentsHandler,
		decisionHandler,
		eventsHandler,
		metricsHandler,
		guardrailsHandler,
		notificationsHandler,
		learningsHandler,
		readinessService,
	)

	authMw := mymiddleware.NewAuthMiddleware(a.cfg.JWT.Secret)

	apiGroup := a.e.Group("/api/v1")

	apiGroup.Use(authMw.HandleWithConfig(mymiddleware.AuthConfig{
		Skipper: func(c echo.Context) bool {
			path := c.Path()

			if strings.HasSuffix(path, "/health") {
				return true
			}
			if strings.HasSuffix(path, "/ready") {
				return true
			}
			if strings.HasSuffix(path, "/decide") {
				return true
			}
			if strings.HasSuffix(path, "/events") {
				return true
			}
			if strings.Contains(path, "/auth/") {
				return true
			}
			if strings.Contains(path, "/swagger") {
				return true
			}
			if strings.Contains(path, "/openapi.json") {
				return true
			}

			return false
		},
	}))

	v1.RegisterHandlers(apiGroup, comp)

	_, err := usersService.CreateUser(ctx, a.cfg.Admin.Email, a.cfg.Admin.Password, models.UserRoleAdmin)
	if err != nil && !errors.Is(err, errorz.ErrUserAlreadyExists) {
		return nil, fmt.Errorf("failed to create an admin: %w", err)
	}

	return a, nil
}

// Start performs a start of all functional services
func (a *App) Start(ctx context.Context, errChan chan<- error) {
	a.l.Info("Starting...")

	go a.decisionEngine.StartPoller(ctx, a.cfg.Pollers.EnginePollerInterval)
	go a.guardrailWorker.Start(ctx)
	go a.notificationService.ProcessNotifications(ctx, a.cfg.Pollers.NotificationsPollerInterval)

	if err := a.e.Start(a.cfg.HttpSrv.Addr); err != nil {
		errChan <- err
	}
}

// Stop performs a graceful shutdown for all components
func (a *App) Stop(ctx context.Context) error {
	a.l.Info("[!] Shutting down...")

	var stopErr error

	a.l.Info("Closing database pool...")
	a.dbPool.Close()

	a.l.Info("Stopping http server...")
	if err := a.e.Shutdown(ctx); err != nil {
		stopErr = errors.Join(stopErr, fmt.Errorf("failed to shutdown http server: %w", err))
	}

	a.l.Info("Stopping notifications worker...")
	a.notificationService.StopWorker()

	a.l.Info("Stopping guardrail worker...")
	a.guardrailWorker.Stop()

	if stopErr != nil {
		return stopErr
	}

	a.l.Info("Stopped gracefully")
	return nil
}

// initDB initializes a new pool for PostgreSQL db
func initDB(ctx context.Context, dbURL string, maxConns int32) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, err
	}

	pool.Config().MaxConns = maxConns

	return pool, nil
}

// initDB sets up PostgreSQL db
func (a *App) initDB(ctx context.Context) error {
	dbPool, err := initDB(ctx, a.cfg.Postgres.URL, a.cfg.Postgres.MaxConns)
	if err != nil {
		return fmt.Errorf("failed to init db connection: %w", err)
	}
	a.dbPool = dbPool
	return nil
}

// migrateDB performs a migration to ensure the schema is up to date
func (a *App) migrateDB() error {
	return db.Migrate(sql.OpenDB(stdlib.GetConnector(*a.dbPool.Config().ConnConfig)))
}

// initEcho sets up a new Echo instance with logger
func (a *App) initEcho() error {
	a.e = echo.New()
	a.e.HideBanner = true
	a.e.HidePort = true
	a.e.Pre(middleware.RemoveTrailingSlashWithConfig(middleware.TrailingSlashConfig{
		Skipper: func(c echo.Context) bool {
			return strings.HasPrefix(c.Request().URL.Path, "/api/v1/swagger")
		},
	}))
	a.e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error == nil {
				a.l.LogAttrs(context.Background(), slog.LevelInfo, "REQUEST",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("ip", v.RemoteIP),
					slog.String("latency", time.Since(v.StartTime).String()),
				)
			} else {
				a.l.LogAttrs(context.Background(), slog.LevelError, "REQUEST_ERROR",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("ip", v.RemoteIP),
					slog.String("latency", time.Since(v.StartTime).String()),
					slog.String("err", v.Error.Error()),
				)
			}
			return nil
		},
	}))
	a.e.Use(middleware.Recover())

	a.e.GET("/api/v1/openapi.json", func(c echo.Context) error {
		spec, err := v1.GetSwagger()
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, errorz.ErrInternalServerError.Error())
		}
		return c.JSON(http.StatusOK, spec)
	})

	swaggerHandler, err := swaggerui.Handler()
	if err != nil {
		return err
	}
	uiHandler := http.StripPrefix("/api/v1/swagger", swaggerHandler)
	a.e.GET("/api/v1/swagger/*", echo.WrapHandler(uiHandler))
	a.e.GET("/api/v1/swagger", func(c echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/api/v1/swagger/")
	})

	a.e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))
	a.e.Use(echoprometheus.NewMiddleware("echo"))

	return nil
}
