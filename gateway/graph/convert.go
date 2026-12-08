package graph

// Преобразования между сообщениями gRPC (protobuf) и моделями GraphQL.

import (
	"context"
	"net/url"
	"strings"

	"github.com/FITHI72/rentestate/gateway/graph/model"
	"github.com/FITHI72/rentestate/gateway/internal/loader"
	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
	integrationv1 "github.com/FITHI72/rentestate/gen/go/integration/v1"
	leasev1 "github.com/FITHI72/rentestate/gen/go/lease/v1"
	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
)

// enumSuffix: PROPERTY_TYPE_APARTMENT → APARTMENT.
func enumSuffix(name, prefix string) string { return strings.TrimPrefix(name, prefix) }

func userToModel(u *authv1.User) *model.User {
	if u == nil {
		return nil
	}
	return &model.User{
		ID: u.GetId(), Email: u.GetEmail(), FullName: u.GetFullName(), Phone: u.GetPhone(),
		Role: model.Role(enumSuffix(u.GetRole().String(), "ROLE_")), CreatedAt: u.GetCreatedAt(),
	}
}

func roleToPB(r model.Role) authv1.Role {
	return authv1.Role(authv1.Role_value["ROLE_"+string(r)])
}

func photoURL(key string) string {
	// /media/properties/<id>/<file> — шлюз проксирует файл из MinIO
	parts := strings.Split(key, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return "/media/" + strings.Join(parts, "/")
}

func propertyToModel(p *propertyv1.Property) *model.Property {
	if p == nil {
		return nil
	}
	m := &model.Property{
		ID: p.GetId(), Title: p.GetTitle(), Description: p.GetDescription(),
		Type: model.PropertyType(enumSuffix(p.GetType().String(), "PROPERTY_TYPE_")),
		City: p.GetCity(), Address: p.GetAddress(), Area: p.GetArea(), Rooms: p.GetRooms(), Floor: p.GetFloor(),
		PricePerMonth: p.GetPricePerMonth(), Deposit: p.GetDeposit(),
		Status:    model.PropertyStatus(enumSuffix(p.GetStatus().String(), "PROPERTY_STATUS_")),
		CreatedAt: p.GetCreatedAt(), OwnerID: p.GetOwnerId(), Photos: []*model.Photo{},
	}
	for _, ph := range p.GetPhotos() {
		m.Photos = append(m.Photos, &model.Photo{ID: ph.GetId(), URL: photoURL(ph.GetObjectKey())})
	}
	return m
}

func propertiesToModel(items []*propertyv1.Property) []*model.Property {
	out := make([]*model.Property, 0, len(items))
	for _, p := range items {
		out = append(out, propertyToModel(p))
	}
	return out
}

func propertyInputToPB(in model.PropertyInput) *propertyv1.PropertyInput {
	desc := ""
	if in.Description != nil {
		desc = *in.Description
	}
	return &propertyv1.PropertyInput{
		Title: in.Title, Description: desc,
		Type: propertyv1.PropertyType(propertyv1.PropertyType_value["PROPERTY_TYPE_"+string(in.Type)]),
		City: in.City, Address: in.Address, Area: in.Area, Rooms: int32(in.Rooms), Floor: int32(in.Floor),
		PricePerMonth: int64(in.PricePerMonth), Deposit: int64(in.Deposit),
	}
}

func applicationToModel(a *leasev1.Application) *model.Application {
	return &model.Application{
		ID: a.GetId(), Message: a.GetMessage(), StartDate: a.GetStartDate(), Months: a.GetMonths(),
		Status:    model.ApplicationStatus(enumSuffix(a.GetStatus().String(), "APPLICATION_STATUS_")),
		CreatedAt: a.GetCreatedAt(), PropertyID: a.GetPropertyId(), TenantID: a.GetTenantId(), LandlordID: a.GetLandlordId(),
	}
}

func applicationsToModel(items []*leasev1.Application) []*model.Application {
	out := make([]*model.Application, 0, len(items))
	for _, a := range items {
		out = append(out, applicationToModel(a))
	}
	return out
}

func paymentToModel(p *leasev1.Payment) *model.Payment {
	m := &model.Payment{
		ID: p.GetId(), Period: p.GetPeriod(), DueDate: p.GetDueDate(), Amount: int(p.GetAmount()),
		Status: model.PaymentStatus(enumSuffix(p.GetStatus().String(), "PAYMENT_STATUS_")),
	}
	if p.GetPaidAt() != "" {
		v := p.GetPaidAt()
		m.PaidAt = &v
	}
	return m
}

func leaseToModel(l *leasev1.Lease) *model.Lease {
	m := &model.Lease{
		ID: l.GetId(), Number: l.GetNumber(), StartDate: l.GetStartDate(), EndDate: l.GetEndDate(),
		MonthlyRent: l.GetMonthlyRent(), Deposit: l.GetDeposit(),
		Status:    model.LeaseStatus(enumSuffix(l.GetStatus().String(), "LEASE_STATUS_")),
		CreatedAt: l.GetCreatedAt(), PropertyID: l.GetPropertyId(), TenantID: l.GetTenantId(),
		LandlordID: l.GetLandlordId(), Payments: []*model.Payment{},
	}
	for _, p := range l.GetPayments() {
		m.Payments = append(m.Payments, paymentToModel(p))
	}
	return m
}

func syncRecordToModel(r *integrationv1.SyncRecord) *model.SyncRecord {
	return &model.SyncRecord{
		ID: r.GetId(), EventType: r.GetEventType(), EntityID: r.GetEntityId(), OnecObject: r.GetOnecObject(),
		OnecRef: r.GetOnecRef(), Status: r.GetStatus(), Error: r.GetError(), Attempts: int(r.GetAttempts()),
		CreatedAt: r.GetCreatedAt(),
	}
}

// loadUser — пользователь через DataLoader (или напрямую, если загрузчика нет).
func (r *Resolver) loadUser(ctx context.Context, id string) (*model.User, error) {
	if l := loader.For(ctx); l != nil {
		u, err := l.Load(ctx, id)
		return userToModel(u), err
	}
	u, err := r.AuthClient.GetUser(ctx, &authv1.GetUserRequest{Id: id})
	return userToModel(u), err
}
