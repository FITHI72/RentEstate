// auth-service — микросервис учётных записей и аутентификации.
// Хранилище: PostgreSQL (auth_db), Redis — счётчик неудачных входов.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/redis/go-redis/v9"

	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
	"github.com/FITHI72/rentestate/pkg/config"
	"github.com/FITHI72/rentestate/pkg/grpcx"
	"github.com/FITHI72/rentestate/pkg/logger"
	"github.com/FITHI72/rentestate/pkg/pgdb"
	"github.com/FITHI72/rentestate/services/auth/internal/grpcapi"
	"github.com/FITHI72/rentestate/services/auth/internal/repository"
	"github.com/FITHI72/rentestate/services/auth/internal/service"
	"github.com/FITHI72/rentestate/services/auth/migrations"
)

func main() {
	log := logger.New("auth-service")
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx := context.Background()

	db, err := pgdb.Connect(ctx, log, config.String("DATABASE_URL", "postgres://rentestate:rentestate@localhost:5432/auth_db?sslmode=disable"))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := pgdb.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}

	rdb := redis.NewClient(&redis.Options{Addr: config.String("REDIS_ADDR", "localhost:6379"), DB: 0})
	defer rdb.Close()

	auth := service.New(repository.NewUsers(db), rdb,
		[]byte(config.String("JWT_SECRET", "dev-secret-change-me")),
		config.Duration("TOKEN_TTL", 24*time.Hour), log)
	if err := auth.EnsureAdmin(ctx, config.String("ADMIN_EMAIL", "admin@rentestate.local"), config.String("ADMIN_PASSWORD", "admin123")); err != nil {
		return err
	}

	srv := grpcx.NewServer(log)
	authv1.RegisterAuthServiceServer(srv, grpcapi.New(auth))
	return grpcx.Serve(ctx, log, srv, config.String("GRPC_ADDR", ":50051"))
}
