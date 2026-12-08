package graph

// Resolver — корневой резолвер (внедрение зависимостей): gRPC-клиенты
// микросервисов, через которые шлюз выполняет запросы.

import (
	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
	integrationv1 "github.com/FITHI72/rentestate/gen/go/integration/v1"
	leasev1 "github.com/FITHI72/rentestate/gen/go/lease/v1"
	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
)

//go:generate go run github.com/99designs/gqlgen generate

type Resolver struct {
	AuthClient        authv1.AuthServiceClient
	PropertyClient    propertyv1.PropertyServiceClient
	LeaseClient       leasev1.LeaseServiceClient
	IntegrationClient integrationv1.IntegrationServiceClient
}
