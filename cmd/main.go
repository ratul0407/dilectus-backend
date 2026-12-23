package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ratul0407/dilectus-go/internal/infrastructure/config"
)

func main() {
	cfg := config.Load()
	port := ":" + cfg.Port

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database")
		os.Exit(1)
	}
	defer pool.Close()

	r := gin.Default()
	r.Run(port)

}
