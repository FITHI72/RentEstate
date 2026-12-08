// Package repository — хранение заявок, договоров и платежей в PostgreSQL.
// Операции, меняющие несколько таблиц, выполняются в одной транзакции
// вместе с записью события в outbox.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FITHI72/rentestate/pkg/apperr"
	"github.com/FITHI72/rentestate/services/lease/internal/domain"
)

// OutboxEvent — событие для публикации через outbox.
type OutboxEvent struct {
	ID      string
	Type    string
	Payload []byte
}

type Repo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

// ---------- заявки ----------

const appCols = `id, property_id, tenant_id, landlord_id, message, start_date, months, status, created_at`

func scanApp(row pgx.Row) (*domain.Application, error) {
	var a domain.Application
	err := row.Scan(&a.ID, &a.PropertyID, &a.TenantID, &a.LandlordID, &a.Message, &a.StartDate, &a.Months, &a.Status, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("заявка не найдена")
	}
	return &a, err
}

func (r *Repo) CreateApplication(ctx context.Context, a *domain.Application) error {
	err := r.db.QueryRow(ctx, `INSERT INTO applications (id, property_id, tenant_id, landlord_id, message, start_date, months, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING created_at`,
		a.ID, a.PropertyID, a.TenantID, a.LandlordID, a.Message, a.StartDate, a.Months, a.Status).Scan(&a.CreatedAt)
	if isUnique(err) {
		return apperr.Conflict("вы уже подали заявку на этот объект, дождитесь решения арендодателя")
	}
	return err
}

func (r *Repo) ListApplications(ctx context.Context, column, userID string) ([]*domain.Application, error) {
	if column != "tenant_id" && column != "landlord_id" {
		return nil, fmt.Errorf("bad column %q", column)
	}
	rows, err := r.db.Query(ctx, `SELECT `+appCols+` FROM applications WHERE `+column+` = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []*domain.Application
	for rows.Next() {
		a, err := scanApp(rows)
		if err != nil {
			return nil, err
		}
		res = append(res, a)
	}
	return res, rows.Err()
}

func (r *Repo) GetApplication(ctx context.Context, id string) (*domain.Application, error) {
	return scanApp(r.db.QueryRow(ctx, `SELECT `+appCols+` FROM applications WHERE id = $1`, id))
}

// ApproveFunc проверяет заявку и строит договор с событием (доменная логика
// передаётся из сервисного слоя, репозиторий отвечает только за транзакцию).
type ApproveFunc func(a *domain.Application, number string) (*domain.Lease, *OutboxEvent, error)

// Approve в одной транзакции: блокирует заявку, создаёт договор и график
// платежей, отклоняет остальные заявки на объект и пишет событие в outbox.
func (r *Repo) Approve(ctx context.Context, appID string, build ApproveFunc) (*domain.Lease, error) {
	var lease *domain.Lease
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		a, err := scanApp(tx.QueryRow(ctx, `SELECT `+appCols+` FROM applications WHERE id = $1 FOR UPDATE`, appID))
		if err != nil {
			return err
		}
		var seq int64
		if err := tx.QueryRow(ctx, `SELECT nextval('lease_number_seq')`).Scan(&seq); err != nil {
			return err
		}
		number := fmt.Sprintf("АР-%d-%05d", time.Now().Year(), seq)
		l, ev, err := build(a, number)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE applications SET status='approved', decided_at=now() WHERE id=$1`, a.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE applications SET status='rejected', decided_at=now()
			WHERE property_id=$1 AND id<>$2 AND status='pending'`, a.PropertyID, a.ID); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `INSERT INTO leases (id, number, application_id, property_id, tenant_id, landlord_id,
			start_date, end_date, monthly_rent, deposit, status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING created_at`,
			l.ID, l.Number, l.ApplicationID, l.PropertyID, l.TenantID, l.LandlordID, l.StartDate, l.EndDate,
			l.MonthlyRent, l.Deposit, l.Status).Scan(&l.CreatedAt)
		if isUnique(err) {
			return apperr.Conflict("на этот объект уже заключён действующий договор")
		}
		if err != nil {
			return err
		}
		batch := &pgx.Batch{}
		for _, p := range l.Payments {
			batch.Queue(`INSERT INTO payments (id, lease_id, period, due_date, amount, status) VALUES ($1,$2,$3,$4,$5,$6)`,
				p.ID, p.LeaseID, p.Period, p.DueDate, p.Amount, p.Status)
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return err
		}
		if err := insertOutbox(ctx, tx, ev); err != nil {
			return err
		}
		lease = l
		return nil
	})
	return lease, err
}

// Reject отклоняет заявку после проверки check.
func (r *Repo) Reject(ctx context.Context, appID string, check func(a *domain.Application) error) (*domain.Application, error) {
	var res *domain.Application
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		a, err := scanApp(tx.QueryRow(ctx, `SELECT `+appCols+` FROM applications WHERE id = $1 FOR UPDATE`, appID))
		if err != nil {
			return err
		}
		if err := check(a); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE applications SET status='rejected', decided_at=now() WHERE id=$1`, a.ID); err != nil {
			return err
		}
		a.Status = domain.AppRejected
		res = a
		return nil
	})
	return res, err
}

// ---------- договоры и платежи ----------

const leaseCols = `id, number, application_id, property_id, tenant_id, landlord_id, start_date, end_date,
	monthly_rent, deposit, status, created_at`

func scanLease(row pgx.Row) (*domain.Lease, error) {
	var l domain.Lease
	err := row.Scan(&l.ID, &l.Number, &l.ApplicationID, &l.PropertyID, &l.TenantID, &l.LandlordID,
		&l.StartDate, &l.EndDate, &l.MonthlyRent, &l.Deposit, &l.Status, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperr.NotFound("договор не найден")
	}
	return &l, err
}

// ListLeases — договоры, где пользователь арендатор или арендодатель (all — для администратора).
func (r *Repo) ListLeases(ctx context.Context, userID string, all bool) ([]*domain.Lease, error) {
	q := `SELECT ` + leaseCols + ` FROM leases WHERE tenant_id = $1 OR landlord_id = $1 ORDER BY created_at DESC`
	args := []any{userID}
	if all {
		q, args = `SELECT `+leaseCols+` FROM leases ORDER BY created_at DESC`, nil
	}
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []*domain.Lease
	for rows.Next() {
		l, err := scanLease(rows)
		if err != nil {
			return nil, err
		}
		res = append(res, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, l := range res {
		if l.Payments, err = r.payments(ctx, r.db, l.ID); err != nil {
			return nil, err
		}
	}
	return res, nil
}

func (r *Repo) GetLease(ctx context.Context, id string) (*domain.Lease, error) {
	l, err := scanLease(r.db.QueryRow(ctx, `SELECT `+leaseCols+` FROM leases WHERE id = $1`, id))
	if err != nil {
		return nil, err
	}
	l.Payments, err = r.payments(ctx, r.db, id)
	return l, err
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (r *Repo) payments(ctx context.Context, q querier, leaseID string) ([]domain.Payment, error) {
	rows, err := q.Query(ctx, `SELECT id, lease_id, period, due_date, amount, status, paid_at
		FROM payments WHERE lease_id = $1 ORDER BY due_date`, leaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []domain.Payment
	for rows.Next() {
		var p domain.Payment
		if err := rows.Scan(&p.ID, &p.LeaseID, &p.Period, &p.DueDate, &p.Amount, &p.Status, &p.PaidAt); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	return res, rows.Err()
}

// PayFunc проверяет возможность оплаты и строит событие payment.paid.
type PayFunc func(l *domain.Lease, p *domain.Payment) (*OutboxEvent, error)

// Pay отмечает платёж оплаченным и пишет событие в outbox (одна транзакция).
func (r *Repo) Pay(ctx context.Context, paymentID string, build PayFunc) (*domain.Payment, error) {
	var res *domain.Payment
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var p domain.Payment
		err := tx.QueryRow(ctx, `SELECT id, lease_id, period, due_date, amount, status, paid_at
			FROM payments WHERE id = $1 FOR UPDATE`, paymentID).
			Scan(&p.ID, &p.LeaseID, &p.Period, &p.DueDate, &p.Amount, &p.Status, &p.PaidAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("платёж не найден")
		}
		if err != nil {
			return err
		}
		l, err := scanLease(tx.QueryRow(ctx, `SELECT `+leaseCols+` FROM leases WHERE id = $1`, p.LeaseID))
		if err != nil {
			return err
		}
		ev, err := build(l, &p)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `UPDATE payments SET status='paid', paid_at=now() WHERE id=$1 RETURNING status, paid_at`, p.ID).
			Scan(&p.Status, &p.PaidAt); err != nil {
			return err
		}
		if err := insertOutbox(ctx, tx, ev); err != nil {
			return err
		}
		res = &p
		return nil
	})
	return res, err
}

func insertOutbox(ctx context.Context, tx pgx.Tx, ev *OutboxEvent) error {
	if ev == nil {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO outbox (id, event_type, payload) VALUES ($1, $2, $3)`, ev.ID, ev.Type, ev.Payload)
	return err
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
