// lease-service — заявки на аренду, договоры и платежи.
// PostgreSQL (lease_db) + Transactional Outbox → RabbitMQ;
// синхронно обращается к property-service по gRPC.
package main

import (
	"context"
	"log/slog"
	"os"

	leasev1 "github.com/FITHI72/rentestate/gen/go/lease/v1"
	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
	"github.com/FITHI72/rentestate/pkg/config"
	"github.com/FITHI72/rentestate/pkg/grpcx"
	"github.com/FITHI72/rentestate/pkg/logger"
	"github.com/FITHI72/rentestate/pkg/pgdb"
	"github.com/FITHI72/rentestate/services/lease/internal/clients"
	"github.com/FITHI72/rentestate/services/lease/internal/grpcapi"
	"github.com/FITHI72/rentestate/services/lease/internal/outbox"
	"github.com/FITHI72/rentestate/services/lease/internal/repository"
	"github.com/FITHI72/rentestate/services/lease/internal/service"
	"github.com/FITHI72/rentestate/services/lease/migrations"
)

func main() {
	log := logger.New("lease-service")
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := pgdb.Connect(ctx, log, config.String("DATABASE_URL", "postgres://rentestate:rentestate@localhost:5432/lease_db?sslmode=disable"))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := pgdb.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}

	propConn, err := grpcx.Dial(config.String("PROPERTY_ADDR", "localhost:50052"))
	if err != nil {
		return err
	}
	defer propConn.Close()

	svc := service.New(repository.New(db), clients.NewProperties(propertyv1.NewPropertyServiceClient(propConn)), log)

	go outbox.NewRelay(db, log, config.String("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")).Run(ctx)

	srv := grpcx.NewServer(log)
	leasev1.RegisterLeaseServiceServer(srv, grpcapi.New(svc))
	return grpcx.Serve(ctx, log, srv, config.String("GRPC_ADDR", ":50053"))
}
