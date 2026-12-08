// api-gateway — единая точка входа для клиентов (паттерн API Gateway).
// Принимает GraphQL-запросы (gqlgen), проверяет JWT, обращается к
// микросервисам по gRPC и агрегирует ответы; отдаёт фото из MinIO.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/ast"
	"google.golang.org/grpc"

	"github.com/FITHI72/rentestate/gateway/graph"
	"github.com/FITHI72/rentestate/gateway/internal/loader"
	"github.com/FITHI72/rentestate/gateway/internal/media"
	mw "github.com/FITHI72/rentestate/gateway/internal/middleware"
	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
	integrationv1 "github.com/FITHI72/rentestate/gen/go/integration/v1"
	leasev1 "github.com/FITHI72/rentestate/gen/go/lease/v1"
	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
	"github.com/FITHI72/rentestate/pkg/config"
	"github.com/FITHI72/rentestate/pkg/grpcx"
	"github.com/FITHI72/rentestate/pkg/logger"
)

func main() {
	log := logger.New("api-gateway")
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	dial := func(env, def string) (*grpc.ClientConn, error) {
		return grpcx.Dial(config.String(env, def))
	}
	authConn, err := dial("AUTH_ADDR", "localhost:50051")
	if err != nil {
		return err
	}
	propConn, err := dial("PROPERTY_ADDR", "localhost:50052")
	if err != nil {
		return err
	}
	leaseConn, err := dial("LEASE_ADDR", "localhost:50053")
	if err != nil {
		return err
	}
	intConn, err := dial("INTEGRATION_ADDR", "localhost:50054")
	if err != nil {
		return err
	}
	defer func() {
		for _, c := range []*grpc.ClientConn{authConn, propConn, leaseConn, intConn} {
			_ = c.Close()
		}
	}()

	authClient := authv1.NewAuthServiceClient(authConn)
	propClient := propertyv1.NewPropertyServiceClient(propConn)
	res := &graph.Resolver{
		AuthClient:        authClient,
		PropertyClient:    propClient,
		LeaseClient:       leasev1.NewLeaseServiceClient(leaseConn),
		IntegrationClient: integrationv1.NewIntegrationServiceClient(intConn),
	}

	gql := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: res}))
	gql.AddTransport(transport.Options{})
	gql.AddTransport(transport.GET{})
	gql.AddTransport(transport.POST{})
	gql.AddTransport(transport.MultipartForm{MaxUploadSize: 6 << 20, MaxMemory: 6 << 20})
	gql.SetQueryCache(lru.New[*ast.QueryDocument](1000))
	gql.Use(extension.Introspection{})
	gql.Use(extension.FixedComplexityLimit(500)) // защита от чрезмерно «тяжёлых» запросов
	gql.Use(extension.AutomaticPersistedQuery{Cache: lru.New[string](100)})
	gql.SetErrorPresenter(mw.ErrorPresenter(log))

	secret := []byte(config.String("JWT_SECRET", "dev-secret-change-me"))
	api := mw.Auth(secret, loader.Middleware(authClient, gql))

	mux := http.NewServeMux()
	mux.Handle("/graphql", api)
	mux.Handle("/playground", playground.Handler("RentEstate GraphQL", "/graphql"))
	mux.Handle("/media/", media.Handler(propClient))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })

	origins := strings.Split(config.String("CORS_ORIGINS", "http://localhost:5173,http://localhost:3000"), ",")
	srv := &http.Server{
		Addr:              config.String("HTTP_ADDR", ":8080"),
		Handler:           mw.Logging(log, mw.CORS(origins, mux)),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	log.Info("API gateway started", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
