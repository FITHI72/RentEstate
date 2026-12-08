// property-service — каталог объектов недвижимости.
// PostgreSQL (property_db) — данные, Redis — кэш, MinIO — фотографии,
// RabbitMQ — подписка на событие lease.signed (объект становится «сдан»).
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"

	"github.com/redis/go-redis/v9"

	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
	"github.com/FITHI72/rentestate/pkg/config"
	"github.com/FITHI72/rentestate/pkg/events"
	"github.com/FITHI72/rentestate/pkg/grpcx"
	"github.com/FITHI72/rentestate/pkg/logger"
	"github.com/FITHI72/rentestate/pkg/pgdb"
	"github.com/FITHI72/rentestate/services/property/internal/cache"
	"github.com/FITHI72/rentestate/services/property/internal/grpcapi"
	"github.com/FITHI72/rentestate/services/property/internal/repository"
	"github.com/FITHI72/rentestate/services/property/internal/service"
	"github.com/FITHI72/rentestate/services/property/internal/storage"
	"github.com/FITHI72/rentestate/services/property/migrations"
)

func main() {
	log := logger.New("property-service")
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := pgdb.Connect(ctx, log, config.String("DATABASE_URL", "postgres://rentestate:rentestate@localhost:5432/property_db?sslmode=disable"))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := pgdb.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}

	rdb := redis.NewClient(&redis.Options{Addr: config.String("REDIS_ADDR", "localhost:6379"), DB: 1})
	defer rdb.Close()

	files, err := storage.New(ctx, log,
		config.String("MINIO_ENDPOINT", "localhost:9000"),
		config.String("MINIO_ACCESS_KEY", "minioadmin"),
		config.String("MINIO_SECRET_KEY", "minioadmin"),
		config.String("MINIO_BUCKET", "property-photos"),
		config.Bool("MINIO_USE_SSL", false))
	if err != nil {
		return err
	}

	svc := service.New(repository.NewProperties(db), cache.New(rdb), files, log)

	// Подписка на события: договор заключён → объект снят с витрины.
	go events.RunConsumer(ctx, log, config.String("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		"property-service.lease-signed", []string{events.LeaseSigned},
		func(ctx context.Context, env events.Envelope) error {
			var p events.LeaseSignedPayload
			if err := json.Unmarshal(env.Payload, &p); err != nil {
				return nil // некорректное сообщение не повторяем
			}
			return svc.MarkRented(ctx, p.PropertyID)
		})

	srv := grpcx.NewServer(log)
	propertyv1.RegisterPropertyServiceServer(srv, grpcapi.New(svc))
	return grpcx.Serve(ctx, log, srv, config.String("GRPC_ADDR", ":50052"))
}
