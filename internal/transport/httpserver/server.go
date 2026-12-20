package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/galaxy-empire-team/bridge-api/internal/config"
	"github.com/galaxy-empire-team/bridge-api/internal/transport/httpserver/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type HttpServer struct {
	server    *gin.Engine
	apiRouter *gin.RouterGroup

	logger *zap.Logger
}

func New(cfg config.Cypher, logger *zap.Logger, metrics middleware.Metrics) (*HttpServer, error) {
	gin.SetMode(gin.ReleaseMode)

	server := gin.New()

	server.Use(
		gin.Recovery(),
		middleware.MetricsMiddleware(metrics),
	)

	// ----- Metrics Routes -----
	server.GET("/metrics", gin.WrapH(promhttp.Handler()))

	apiRoutes := server.Group("/api/v1")
	apiRoutes.Use(
		middleware.UseCustomWriter(),
		middleware.HideInternalError(logger),
		middleware.LoggingMiddleware(logger),
	)

	authMiddleware, err := middleware.Authorization(cfg.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("middleware.Authorization(): %w", err)
	}

	apiRoutes.Use(authMiddleware)

	return &HttpServer{
		server:    server,
		apiRouter: apiRoutes,
		logger:    logger,
	}, nil
}

func (s *HttpServer) Start(ctx context.Context, cfg config.HTTPServer) (func(context.Context) error, error) {
	srv := &http.Server{
		Addr:              cfg.Endpoint,
		Handler:           s.server,
		ReadTimeout:       120 * time.Second,
		ReadHeaderTimeout: 120 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		s.logger.Info("---  http server started  ---", zap.String("endpoint", cfg.Endpoint))

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	return func(ctx context.Context) error {
		if err := srv.Shutdown(ctx); err != nil { //nolint:contextcheck
			return fmt.Errorf("server.Shutdown(): %w", err)
		}

		return nil
	}, nil
}
