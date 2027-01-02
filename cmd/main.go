package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ratul0407/dilectus-go/internal/application/services"
	"github.com/ratul0407/dilectus-go/internal/infrastructure/config"
	postgres2 "github.com/ratul0407/dilectus-go/internal/infrastructure/db/postgres"
	"github.com/ratul0407/dilectus-go/internal/infrastructure/outbox"
	"github.com/ratul0407/dilectus-go/internal/interface/api/rest"
)

func main() {
	cfg := config.Load()
	port := ":" + cfg.Port

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := postgres2.NewConnection(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}

	defer pool.Close()

	queries := postgres2.NewQueries(pool)

	// repositories
	candidateRepo := postgres2.NewSqlcCandidateRepository(pool)
	recruiterRepo := postgres2.NewSqlcRecruiterRepository(pool)
	organizationRepo := postgres2.NewSqlcOrganizationRepository(pool)
	idempotencyRepo := postgres2.NewSqlcIdempotencyRepository(queries)

	// services
	candidateService := services.NewCandidateService(candidateRepo, idempotencyRepo)
	recruiterService := services.NewRecruiterService(recruiterRepo, idempotencyRepo)
	organizationService := services.NewOrganizationService(organizationRepo, idempotencyRepo)

	r := gin.Default()

	// controllers
	rest.NewCandidateController(r, candidateService)
	rest.NewRecruiterController(r, recruiterService)
	rest.NewOrganizationController(r, organizationService)

	srv := &http.Server{
		Addr:    port,
		Handler: r.Handler(),
	}
	relay := outbox.NewRelay(queries, outbox.SlogPublisher{}, 5*time.Second)
	go relay.Start(ctx)
	srvErr := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			srvErr <- err
		}
	}()
	log.Println("server started", slog.String("addr", port))
	select {
	case err := <-srvErr:
		log.Fatal("server failed to start", slog.Any("error", err))
		os.Exit(1)
	case <-ctx.Done():
		log.Println("shutdown signal received; draining in-flight requests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("graceful shutdown failed", slog.Any("error", err))
		os.Exit(1)
	}

}
