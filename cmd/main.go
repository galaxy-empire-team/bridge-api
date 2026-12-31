package main

import (
	"fmt"
	"log"

	"github.com/galaxy-empire-team/bridge-api/internal/application"
	"github.com/galaxy-empire-team/bridge-api/internal/config"
	"github.com/galaxy-empire-team/bridge-api/internal/db"
	"github.com/galaxy-empire-team/bridge-api/internal/metrics"
	repository "github.com/galaxy-empire-team/bridge-api/internal/repository"
	eventservice "github.com/galaxy-empire-team/bridge-api/internal/service/event"
	gameconfigservice "github.com/galaxy-empire-team/bridge-api/internal/service/gameconfig"
	missionservice "github.com/galaxy-empire-team/bridge-api/internal/service/mission"
	onboardingservice "github.com/galaxy-empire-team/bridge-api/internal/service/onboarding"
	planetservice "github.com/galaxy-empire-team/bridge-api/internal/service/planet"
	ratingservice "github.com/galaxy-empire-team/bridge-api/internal/service/rating"
	statsservice "github.com/galaxy-empire-team/bridge-api/internal/service/stats"
	systemservice "github.com/galaxy-empire-team/bridge-api/internal/service/system"
	systemtimeservice "github.com/galaxy-empire-team/bridge-api/internal/service/systemtime"
	traderservice "github.com/galaxy-empire-team/bridge-api/internal/service/trader"
	userservice "github.com/galaxy-empire-team/bridge-api/internal/service/user"
	eventstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/event"
	gameconfigstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/gameconfig"
	missionstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/mission"
	onboardingstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/onboarding"
	planetstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/planet"
	ratingstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/rating"
	researchstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/research"
	systemstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/system"
	"github.com/galaxy-empire-team/bridge-api/internal/storage/txmanager"
	userstorage "github.com/galaxy-empire-team/bridge-api/internal/storage/user"
	"github.com/galaxy-empire-team/bridge-api/internal/transport/grpcserver"
	"github.com/galaxy-empire-team/bridge-api/internal/transport/httpserver"
	"github.com/galaxy-empire-team/bridge-api/pkg/registry"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("config.New(): %w", err)
	}

	ctx, app, err := application.New(cfg.App)
	if err != nil {
		return fmt.Errorf("application.New(): %w", err)
	}

	// initialize pgx infra
	db, err := db.New(ctx, cfg.PgConn)
	if err != nil {
		return fmt.Errorf("db.New(): %w", err)
	}
	defer db.Close()

	// initialize metrics client
	metricsClient := metrics.NewPrometheusClient()

	// initialize storages
	txManager := txmanager.New(db)
	userStorage := userstorage.New(db)
	planetStorage := planetstorage.New(db)
	systemStorage := systemstorage.New(db)
	missionStorage := missionstorage.New(db)
	eventStorage := eventstorage.New(db)
	researchStorage := researchstorage.New(db)
	ratingStorage := ratingstorage.New(db)
	gameConfigStorage := gameconfigstorage.New(db)
	onboardingStorage := onboardingstorage.New(db)

	// initialize registry
	reg, err := registry.New(ctx, db.Pool)
	if err != nil {
		return fmt.Errorf("registry.New(): %w", err)
	}

	// initialize repositories
	repo := repository.New(txManager, planetStorage, researchStorage, reg)

	// initialize services
	userService := userservice.New(userStorage)
	ratingService := ratingservice.New(ratingStorage, userStorage, repo)
	planetService := planetservice.New(planetStorage, researchStorage, repo, txManager, reg, app.ComponentLogger("planetService"))
	eventService := eventservice.New(txManager, eventStorage, planetStorage, researchStorage, repo, reg)
	missionService := missionservice.New(txManager, planetStorage, missionStorage, researchStorage, repo, reg)
	systemService := systemservice.New(planetStorage, systemStorage)
	traderService := traderservice.New(txManager, planetStorage, repo, reg)
	systemTimeService := systemtimeservice.New()
	onboardingService := onboardingservice.New(txManager, onboardingStorage, ratingStorage, repo, reg)
	statsService := statsservice.New()

	gameConfigService, err := gameconfigservice.New(ctx, gameConfigStorage)
	if err != nil {
		return fmt.Errorf("gameconfigservice.New(): %w", err)
	}

	// initialize http server
	httpServer, err := httpserver.New(cfg.Cypher, app.ComponentLogger("httpserver"), metricsClient)
	if err != nil {
		return fmt.Errorf("httpserver.New(): %w", err)
	}

	httpServer.RegisterRoutes(
		userService,
		ratingService,
		planetService,
		eventService,
		missionService,
		systemService,
		gameConfigService,
		traderService,
		systemTimeService,
		onboardingService,
		statsService,
	)

	shutdownFunc, err := httpServer.Start(ctx, cfg.HTTPServer)
	if err != nil {
		return fmt.Errorf("httpServer.Start(): %w", err)
	}

	app.AddGracefulFunc(shutdownFunc)

	// initialize gRPC server
	grpcServer := grpcserver.New(planetService, app.ComponentLogger("grpcserver"))

	shutdownFunc, err = grpcServer.Start(cfg.GRPCServer)
	if err != nil {
		return fmt.Errorf("grpcServer.Start(): %w", err)
	}

	app.AddGracefulFunc(shutdownFunc)

	return app.WaitAndShutdown(ctx)
}
