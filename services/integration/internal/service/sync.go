// Package service — выгрузка данных об аренде в 1С:Бухгалтерию.
// Обрабатывает события RabbitMQ:
//   - lease.signed → контрагент (арендатор) и договор контрагента;
//   - payment.paid → документ «Поступление на расчётный счёт».
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
	"github.com/FITHI72/rentestate/pkg/events"
	"github.com/FITHI72/rentestate/services/integration/internal/onec"
	"github.com/FITHI72/rentestate/services/integration/internal/repository"
)

// oneCZone — часовой пояс информационной базы 1С (Москва, UTC+3).
var oneCZone = time.FixedZone("MSK", 3*60*60)

// MaxAttempts — после стольких неудач событие помечается failed и
// больше не повторяется автоматически (разбирается администратором).
const MaxAttempts = 5

// OneC — порт OData-клиента 1С.
type OneC interface {
	Create(ctx context.Context, object string, body any) (string, error)
}

// Users — порт auth-service (данные арендатора для карточки контрагента).
type Users interface {
	GetUser(ctx context.Context, id string) (*authv1.User, error)
}

type Sync struct {
	repo  *repository.Repo
	onec  OneC
	users Users
	log   *slog.Logger
}

func New(repo *repository.Repo, onec OneC, users Users, log *slog.Logger) *Sync {
	return &Sync{repo: repo, onec: onec, users: users, log: log}
}

// Handle — обработчик событий (идемпотентный).
func (s *Sync) Handle(ctx context.Context, env events.Envelope) error {
	done, err := s.repo.Processed(ctx, env.ID)
	if err != nil {
		return err
	}
	if done {
		s.log.Info("event already synced, skipping", "id", env.ID)
		return nil
	}

	var entityID, object, ref string
	switch env.Type {
	case events.LeaseSigned:
		var p events.LeaseSignedPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return nil
		}
		entityID = p.LeaseID
		object = onec.CatalogContracts
		ref, err = s.syncLease(ctx, p)
	case events.PaymentPaid:
		var p events.PaymentPaidPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return nil
		}
		entityID = p.PaymentID
		object = onec.DocumentBankReceipt
		ref, err = s.syncPayment(ctx, p)
	default:
		return nil
	}

	rec := repository.Record{ID: uuid.NewString(), EventID: env.ID, EventType: env.Type, EntityID: entityID,
		OnecObject: object, OnecRef: ref, Status: "sent"}
	if err != nil {
		rec.Status, rec.Error = "retrying", err.Error()
	}
	attempts, lerr := s.repo.Upsert(ctx, rec)
	if lerr != nil {
		return lerr
	}
	if err != nil {
		if attempts >= MaxAttempts {
			s.log.Error("1C sync failed permanently", "event", env.ID, "type", env.Type, "err", err)
			return s.repo.MarkFailed(ctx, env.ID) // nil → сообщение подтверждается
		}
		return err // RabbitMQ доставит событие повторно
	}
	s.log.Info("synced to 1C", "event", env.Type, "object", object, "ref", ref)
	return nil
}

// syncLease: контрагент создаётся один раз на арендатора, договор — на каждый договор аренды.
func (s *Sync) syncLease(ctx context.Context, p events.LeaseSignedPayload) (string, error) {
	cpRef, err := s.ensureCounterparty(ctx, p.TenantID)
	if err != nil {
		return "", err
	}
	if ref, ok, err := s.repo.Ref(ctx, "lease", p.LeaseID); err != nil || ok {
		return ref, err
	}
	date := p.StartDate + "T00:00:00"
	ref, err := s.onec.Create(ctx, onec.CatalogContracts, onec.Contract{
		Description: fmt.Sprintf("Договор аренды № %s от %s", p.Number, p.StartDate),
		OwnerKey:    cpRef,
		Kind:        "СПокупателем",
		Number:      p.Number,
		Date:        date,
		Comment:     fmt.Sprintf("%s; аренда %d ₽/мес., залог %d ₽; до %s", p.PropertyTitle, p.MonthlyRent, p.Deposit, p.EndDate),
	})
	if err != nil {
		return "", err
	}
	return ref, s.repo.SaveRef(ctx, "lease", p.LeaseID, onec.CatalogContracts, ref)
}

func (s *Sync) ensureCounterparty(ctx context.Context, tenantID string) (string, error) {
	if ref, ok, err := s.repo.Ref(ctx, "tenant", tenantID); err != nil || ok {
		return ref, err
	}
	u, err := s.users.GetUser(ctx, tenantID)
	if err != nil {
		return "", fmt.Errorf("get tenant: %w", err)
	}
	ref, err := s.onec.Create(ctx, onec.CatalogCounterparties, onec.Counterparty{
		Description:       u.GetFullName(),
		FullName:          u.GetFullName(),
		LegalOrIndividual: "ФизическоеЛицо",
		Comment:           fmt.Sprintf("Арендатор RentEstate; %s; %s", u.GetEmail(), u.GetPhone()),
	})
	if err != nil {
		return "", err
	}
	return ref, s.repo.SaveRef(ctx, "tenant", tenantID, onec.CatalogCounterparties, ref)
}

func (s *Sync) syncPayment(ctx context.Context, p events.PaymentPaidPayload) (string, error) {
	cpRef, ok, err := s.repo.Ref(ctx, "tenant", p.TenantID)
	if err != nil {
		return "", err
	}
	contractRef, ok2, err := s.repo.Ref(ctx, "lease", p.LeaseID)
	if err != nil {
		return "", err
	}
	if !ok || !ok2 {
		// договор ещё не выгружен (события обрабатываются асинхронно) — повторим позже
		return "", fmt.Errorf("договор %s ещё не выгружен в 1С", p.LeaseNumber)
	}
	paidAt, err := time.Parse(time.RFC3339, p.PaidAt)
	if err != nil {
		paidAt = time.Now()
	}
	return s.onec.Create(ctx, onec.DocumentBankReceipt, onec.BankReceipt{
		Date:            paidAt.In(oneCZone).Format("2006-01-02T15:04:05"), // 1С хранит местное время
		OperationKind:   "ОплатаПокупателя",
		CounterpartyKey: cpRef,
		ContractKey:     contractRef,
		Amount:          float64(p.Amount),
		Purpose:         fmt.Sprintf("Оплата аренды по договору № %s за %s", p.LeaseNumber, p.Period),
		Comment:         "Выгружено из RentEstate, платёж " + p.PaymentID,
	})
}

// Records — журнал обмена для администратора.
func (s *Sync) Records(ctx context.Context, limit int32) ([]repository.Record, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.repo.List(ctx, limit)
}
