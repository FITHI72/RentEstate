// integration-service — интеграция с 1С:Бухгалтерия через OData.
// Подписан на события lease.signed и payment.paid (RabbitMQ), хранит
// соответствия объектов и журнал обмена в PostgreSQL (integration_db).
package main

import (
	"context"
	"log/slog"
	"os"

	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
	integrationv1 "github.com/FITHI72/rentestate/gen/go/integration/v1"
	"github.com/FITHI72/rentestate/pkg/config"
	"github.com/FITHI72/rentestate/pkg/events"
	"github.com/FITHI72/rentestate/pkg/grpcx"
	"github.com/FITHI72/rentestate/pkg/logger"
	"github.com/FITHI72/rentestate/pkg/pgdb"
	"github.com/FITHI72/rentestate/services/integration/internal/grpcapi"
	"github.com/FITHI72/rentestate/services/integration/internal/onec"
	"github.com/FITHI72/rentestate/services/integration/internal/repository"
	"github.com/FITHI72/rentestate/services/integration/internal/service"
	"github.com/FITHI72/rentestate/services/integration/migrations"
)

func main() {
	log := logger.New("integration-service")
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := pgdb.Connect(ctx, log, config.String("DATABASE_URL", "postgres://rentestate:rentestate@localhost:5432/integration_db?sslmode=disable"))
	if err != nil {
		return err
	}
	defer db.Close()
	if err := pgdb.Migrate(ctx, db, migrations.FS); err != nil {
		return err
	}

	authConn, err := grpcx.Dial(config.String("AUTH_ADDR", "localhost:50051"))
	if err != nil {
		return err
	}
	defer authConn.Close()

	client := onec.New(
		config.String("ONEC_ODATA_URL", "http://localhost:8090/accounting/odata/standard.odata"),
		config.String("ONEC_USER", "odata"), config.String("ONEC_PASSWORD", "odata"))
	sync := service.New(repository.New(db), client, usersAdapter{authv1.NewAuthServiceClient(authConn)}, log)

	go events.RunConsumer(ctx, log, config.String("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		"integration-service.onec", []string{events.LeaseSigned, events.PaymentPaid}, sync.Handle)

	srv := grpcx.NewServer(log)
	integrationv1.RegisterIntegrationServiceServer(srv, grpcapi.New(sync))
	return grpcx.Serve(ctx, log, srv, config.String("GRPC_ADDR", ":50054"))
}

type usersAdapter struct{ c authv1.AuthServiceClient }

func (a usersAdapter) GetUser(ctx context.Context, id string) (*authv1.User, error) {
	return a.c.GetUser(ctx, &authv1.GetUserRequest{Id: id})
}
