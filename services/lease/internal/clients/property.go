// Package clients — адаптеры к соседним микросервисам (gRPC).
package clients

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
	"github.com/FITHI72/rentestate/pkg/apperr"
)

// PropertyInfo — сведения об объекте, нужные для оформления аренды.
type PropertyInfo struct {
	ID            string
	OwnerID       string
	Title         string
	PricePerMonth int64
	Deposit       int64
	Available     bool
}

// Properties — клиент property-service.
type Properties struct {
	c propertyv1.PropertyServiceClient
}

func NewProperties(c propertyv1.PropertyServiceClient) *Properties { return &Properties{c: c} }

func (p *Properties) Get(ctx context.Context, id string) (*PropertyInfo, error) {
	pr, err := p.c.GetProperty(ctx, &propertyv1.GetPropertyRequest{Id: id})
	if status.Code(err) == codes.NotFound {
		return nil, apperr.NotFound("объект не найден")
	}
	if err != nil {
		return nil, err
	}
	return &PropertyInfo{
		ID: pr.GetId(), OwnerID: pr.GetOwnerId(), Title: pr.GetTitle(),
		PricePerMonth: pr.GetPricePerMonth(), Deposit: pr.GetDeposit(),
		Available: pr.GetStatus() == propertyv1.PropertyStatus_PROPERTY_STATUS_AVAILABLE,
	}, nil
}
