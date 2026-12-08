// Package service — бизнес-логика аренды: подача и рассмотрение заявок,
// заключение договора, график и оплата платежей.
package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/FITHI72/rentestate/pkg/apperr"
	"github.com/FITHI72/rentestate/pkg/authctx"
	"github.com/FITHI72/rentestate/pkg/events"
	"github.com/FITHI72/rentestate/services/lease/internal/clients"
	"github.com/FITHI72/rentestate/services/lease/internal/domain"
	"github.com/FITHI72/rentestate/services/lease/internal/repository"
)

// Repository — порт хранилища.
type Repository interface {
	CreateApplication(ctx context.Context, a *domain.Application) error
	ListApplications(ctx context.Context, column, userID string) ([]*domain.Application, error)
	GetApplication(ctx context.Context, id string) (*domain.Application, error)
	Approve(ctx context.Context, appID string, build repository.ApproveFunc) (*domain.Lease, error)
	Reject(ctx context.Context, appID string, check func(a *domain.Application) error) (*domain.Application, error)
	ListLeases(ctx context.Context, userID string, all bool) ([]*domain.Lease, error)
	GetLease(ctx context.Context, id string) (*domain.Lease, error)
	Pay(ctx context.Context, paymentID string, build repository.PayFunc) (*domain.Payment, error)
}

// Catalog — порт каталога объектов (property-service).
type Catalog interface {
	Get(ctx context.Context, id string) (*clients.PropertyInfo, error)
}

type Leases struct {
	repo    Repository
	catalog Catalog
	log     *slog.Logger
	now     func() time.Time
}

func New(repo Repository, catalog Catalog, log *slog.Logger) *Leases {
	return &Leases{repo: repo, catalog: catalog, log: log, now: time.Now}
}

// ApplyInput — данные заявки.
type ApplyInput struct {
	PropertyID string
	Message    string
	StartDate  string // YYYY-MM-DD
	Months     int32
}

// Apply — арендатор подаёт заявку на свободный объект.
func (s *Leases) Apply(ctx context.Context, in ApplyInput) (*domain.Application, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	if u.Role != authctx.RoleTenant {
		return nil, apperr.Forbidden("подавать заявки может только арендатор")
	}
	start, err := time.Parse("2006-01-02", in.StartDate)
	if err != nil {
		return nil, apperr.Invalid("дата начала должна быть в формате ГГГГ-ММ-ДД")
	}
	today := truncate(s.now())
	if start.Before(today) {
		return nil, apperr.Invalid("дата начала аренды не может быть в прошлом")
	}
	if in.Months < 1 || in.Months > 36 {
		return nil, apperr.Invalid("срок аренды — от 1 до 36 месяцев")
	}
	if _, err := uuid.Parse(in.PropertyID); err != nil {
		return nil, apperr.NotFound("объект не найден")
	}
	// синхронный вызов property-service по gRPC
	prop, err := s.catalog.Get(ctx, in.PropertyID)
	if err != nil {
		return nil, err
	}
	if !prop.Available {
		return nil, apperr.Conflict("объект уже сдан или снят с публикации")
	}
	if prop.OwnerID == u.ID {
		return nil, apperr.Invalid("нельзя арендовать собственный объект")
	}
	a := &domain.Application{
		ID: uuid.NewString(), PropertyID: prop.ID, TenantID: u.ID, LandlordID: prop.OwnerID,
		Message: strings.TrimSpace(in.Message), StartDate: start, Months: in.Months, Status: domain.AppPending,
	}
	if err := s.repo.CreateApplication(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

// TenantApplications — заявки текущего арендатора.
func (s *Leases) TenantApplications(ctx context.Context) ([]*domain.Application, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListApplications(ctx, "tenant_id", u.ID)
}

// LandlordApplications — входящие заявки арендодателя.
func (s *Leases) LandlordApplications(ctx context.Context) ([]*domain.Application, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListApplications(ctx, "landlord_id", u.ID)
}

// Approve — арендодатель одобряет заявку: заключается договор, строится
// график платежей, в outbox пишется событие lease.signed.
func (s *Leases) Approve(ctx context.Context, appID string) (*domain.Lease, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	pre, err := s.repo.GetApplication(ctx, appID)
	if err != nil {
		return nil, err
	}
	if pre.LandlordID != u.ID && u.Role != authctx.RoleAdmin {
		return nil, apperr.Forbidden("решение по заявке принимает владелец объекта")
	}
	// актуальная цена и залог берутся из каталога на момент заключения договора
	prop, err := s.catalog.Get(ctx, pre.PropertyID)
	if err != nil {
		return nil, err
	}
	if !prop.Available {
		return nil, apperr.Conflict("объект уже сдан или снят с публикации")
	}

	return s.repo.Approve(ctx, appID, func(a *domain.Application, number string) (*domain.Lease, *repository.OutboxEvent, error) {
		if a.Status != domain.AppPending {
			return nil, nil, apperr.Conflict("заявка уже рассмотрена")
		}
		l := &domain.Lease{
			ID: uuid.NewString(), Number: number, ApplicationID: a.ID, PropertyID: a.PropertyID,
			TenantID: a.TenantID, LandlordID: a.LandlordID, StartDate: a.StartDate,
			EndDate:     a.StartDate.AddDate(0, int(a.Months), 0),
			MonthlyRent: prop.PricePerMonth, Deposit: prop.Deposit, Status: domain.LeaseActive,
		}
		l.Payments = domain.BuildSchedule(l.ID, l.StartDate, a.Months, l.MonthlyRent, uuid.NewString)
		ev, err := newEvent(events.LeaseSigned, events.LeaseSignedPayload{
			LeaseID: l.ID, Number: l.Number, PropertyID: l.PropertyID, PropertyTitle: prop.Title,
			TenantID: l.TenantID, LandlordID: l.LandlordID,
			StartDate: l.StartDate.Format("2006-01-02"), EndDate: l.EndDate.Format("2006-01-02"),
			MonthlyRent: l.MonthlyRent, Deposit: l.Deposit,
		})
		return l, ev, err
	})
}

// Reject — арендодатель отклоняет заявку.
func (s *Leases) Reject(ctx context.Context, appID string) (*domain.Application, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(appID); err != nil {
		return nil, apperr.NotFound("заявка не найдена")
	}
	return s.repo.Reject(ctx, appID, func(a *domain.Application) error {
		if a.LandlordID != u.ID && u.Role != authctx.RoleAdmin {
			return apperr.Forbidden("решение по заявке принимает владелец объекта")
		}
		if a.Status != domain.AppPending {
			return apperr.Conflict("заявка уже рассмотрена")
		}
		return nil
	})
}

// Leases — договоры пользователя (администратор видит все).
func (s *Leases) Leases(ctx context.Context) ([]*domain.Lease, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.ListLeases(ctx, u.ID, u.Role == authctx.RoleAdmin)
}

// Lease — договор с графиком платежей; доступен сторонам договора.
func (s *Leases) Lease(ctx context.Context, id string) (*domain.Lease, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperr.NotFound("договор не найден")
	}
	l, err := s.repo.GetLease(ctx, id)
	if err != nil {
		return nil, err
	}
	if l.TenantID != u.ID && l.LandlordID != u.ID && u.Role != authctx.RoleAdmin {
		return nil, apperr.Forbidden("нет доступа к договору")
	}
	return l, nil
}

// Pay — арендатор оплачивает платёж (в прототипе оплата имитируется);
// событие payment.paid уходит в 1С через integration-service.
func (s *Leases) Pay(ctx context.Context, paymentID string) (*domain.Payment, error) {
	u, err := requireUser(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(paymentID); err != nil {
		return nil, apperr.NotFound("платёж не найден")
	}
	return s.repo.Pay(ctx, paymentID, func(l *domain.Lease, p *domain.Payment) (*repository.OutboxEvent, error) {
		if l.TenantID != u.ID {
			return nil, apperr.Forbidden("оплатить платёж может только арендатор по договору")
		}
		if l.Status != domain.LeaseActive {
			return nil, apperr.Conflict("договор не действует")
		}
		if p.Status == domain.PayPaid {
			return nil, apperr.Conflict("платёж уже оплачен")
		}
		return newEvent(events.PaymentPaid, events.PaymentPaidPayload{
			PaymentID: p.ID, LeaseID: l.ID, LeaseNumber: l.Number, TenantID: l.TenantID,
			Period: p.Period.Format("2006-01"), Amount: p.Amount, PaidAt: s.now().UTC().Format(time.RFC3339),
		})
	})
}

// Now — текущее время (для вычисления просрочки в транспортном слое).
func (s *Leases) Now() time.Time { return s.now() }

func newEvent(typ string, payload any) (*repository.OutboxEvent, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return &repository.OutboxEvent{ID: uuid.NewString(), Type: typ, Payload: b}, nil
}

func requireUser(ctx context.Context) (authctx.User, error) {
	u, ok := authctx.From(ctx)
	if !ok {
		return u, apperr.Unauthenticated("требуется вход")
	}
	return u, nil
}

func truncate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
