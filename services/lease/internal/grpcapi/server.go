// Package grpcapi — gRPC-транспорт lease-service.
package grpcapi

import (
	"context"
	"time"

	leasev1 "github.com/FITHI72/rentestate/gen/go/lease/v1"
	"github.com/FITHI72/rentestate/services/lease/internal/domain"
	"github.com/FITHI72/rentestate/services/lease/internal/service"
)

type Server struct {
	leasev1.UnimplementedLeaseServiceServer
	svc *service.Leases
}

func New(svc *service.Leases) *Server { return &Server{svc: svc} }

func (s *Server) CreateApplication(ctx context.Context, r *leasev1.CreateApplicationRequest) (*leasev1.Application, error) {
	a, err := s.svc.Apply(ctx, service.ApplyInput{
		PropertyID: r.GetPropertyId(), Message: r.GetMessage(), StartDate: r.GetStartDate(), Months: r.GetMonths(),
	})
	if err != nil {
		return nil, err
	}
	return appToPB(a), nil
}

// Пользователь берётся из контекста (заголовки шлюза), поле user_id
// запроса оставлено для совместимости и не используется для авторизации.
func (s *Server) ListTenantApplications(ctx context.Context, _ *leasev1.ListByUserRequest) (*leasev1.ListApplicationsResponse, error) {
	items, err := s.svc.TenantApplications(ctx)
	if err != nil {
		return nil, err
	}
	return &leasev1.ListApplicationsResponse{Items: appsToPB(items)}, nil
}

func (s *Server) ListLandlordApplications(ctx context.Context, _ *leasev1.ListByUserRequest) (*leasev1.ListApplicationsResponse, error) {
	items, err := s.svc.LandlordApplications(ctx)
	if err != nil {
		return nil, err
	}
	return &leasev1.ListApplicationsResponse{Items: appsToPB(items)}, nil
}

func (s *Server) ApproveApplication(ctx context.Context, r *leasev1.DecideApplicationRequest) (*leasev1.Lease, error) {
	l, err := s.svc.Approve(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	return s.leaseToPB(l), nil
}

func (s *Server) RejectApplication(ctx context.Context, r *leasev1.DecideApplicationRequest) (*leasev1.Application, error) {
	a, err := s.svc.Reject(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	return appToPB(a), nil
}

func (s *Server) ListLeases(ctx context.Context, _ *leasev1.ListByUserRequest) (*leasev1.ListLeasesResponse, error) {
	items, err := s.svc.Leases(ctx)
	if err != nil {
		return nil, err
	}
	resp := &leasev1.ListLeasesResponse{}
	for _, l := range items {
		resp.Items = append(resp.Items, s.leaseToPB(l))
	}
	return resp, nil
}

func (s *Server) GetLease(ctx context.Context, r *leasev1.GetLeaseRequest) (*leasev1.Lease, error) {
	l, err := s.svc.Lease(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	return s.leaseToPB(l), nil
}

func (s *Server) PayPayment(ctx context.Context, r *leasev1.PayPaymentRequest) (*leasev1.Payment, error) {
	p, err := s.svc.Pay(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	return paymentToPB(*p, s.svc.Now()), nil
}

// --- преобразования ---

const dateFmt = "2006-01-02"

var appStatus = map[string]leasev1.ApplicationStatus{
	domain.AppPending:  leasev1.ApplicationStatus_APPLICATION_STATUS_PENDING,
	domain.AppApproved: leasev1.ApplicationStatus_APPLICATION_STATUS_APPROVED,
	domain.AppRejected: leasev1.ApplicationStatus_APPLICATION_STATUS_REJECTED,
}

var leaseStatus = map[string]leasev1.LeaseStatus{
	domain.LeaseActive:     leasev1.LeaseStatus_LEASE_STATUS_ACTIVE,
	domain.LeaseCompleted:  leasev1.LeaseStatus_LEASE_STATUS_COMPLETED,
	domain.LeaseTerminated: leasev1.LeaseStatus_LEASE_STATUS_TERMINATED,
}

var payStatus = map[string]leasev1.PaymentStatus{
	domain.PayPending: leasev1.PaymentStatus_PAYMENT_STATUS_PENDING,
	domain.PayPaid:    leasev1.PaymentStatus_PAYMENT_STATUS_PAID,
	domain.PayOverdue: leasev1.PaymentStatus_PAYMENT_STATUS_OVERDUE,
}

func appToPB(a *domain.Application) *leasev1.Application {
	return &leasev1.Application{
		Id: a.ID, PropertyId: a.PropertyID, TenantId: a.TenantID, LandlordId: a.LandlordID, Message: a.Message,
		StartDate: a.StartDate.Format(dateFmt), Months: a.Months, Status: appStatus[a.Status],
		CreatedAt: a.CreatedAt.Format(time.RFC3339),
	}
}

func appsToPB(items []*domain.Application) []*leasev1.Application {
	out := make([]*leasev1.Application, 0, len(items))
	for _, a := range items {
		out = append(out, appToPB(a))
	}
	return out
}

func (s *Server) leaseToPB(l *domain.Lease) *leasev1.Lease {
	out := &leasev1.Lease{
		Id: l.ID, Number: l.Number, ApplicationId: l.ApplicationID, PropertyId: l.PropertyID,
		TenantId: l.TenantID, LandlordId: l.LandlordID, StartDate: l.StartDate.Format(dateFmt),
		EndDate: l.EndDate.Format(dateFmt), MonthlyRent: l.MonthlyRent, Deposit: l.Deposit,
		Status: leaseStatus[l.Status], CreatedAt: l.CreatedAt.Format(time.RFC3339),
	}
	now := s.svc.Now()
	for _, p := range l.Payments {
		out.Payments = append(out.Payments, paymentToPB(p, now))
	}
	return out
}

func paymentToPB(p domain.Payment, now time.Time) *leasev1.Payment {
	out := &leasev1.Payment{
		Id: p.ID, LeaseId: p.LeaseID, Period: p.Period.Format("2006-01"), DueDate: p.DueDate.Format(dateFmt),
		Amount: p.Amount, Status: payStatus[p.EffectiveStatus(now)],
	}
	if p.PaidAt != nil {
		out.PaidAt = p.PaidAt.Format(time.RFC3339)
	}
	return out
}
