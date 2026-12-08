// Package repository — соответствия объектов с 1С и журнал обмена.
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repo { return &Repo{db: db} }

// Ref возвращает Ref_Key объекта 1С для сущности; ok=false — ещё не выгружена.
func (r *Repo) Ref(ctx context.Context, entityType, entityID string) (string, bool, error) {
	var ref string
	err := r.db.QueryRow(ctx, `SELECT ref_key::text FROM onec_refs WHERE entity_type=$1 AND entity_id=$2`,
		entityType, entityID).Scan(&ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return ref, err == nil, err
}

func (r *Repo) SaveRef(ctx context.Context, entityType, entityID, object, ref string) error {
	_, err := r.db.Exec(ctx, `INSERT INTO onec_refs (entity_type, entity_id, onec_object, ref_key)
		VALUES ($1,$2,$3,$4) ON CONFLICT (entity_type, entity_id) DO NOTHING`, entityType, entityID, object, ref)
	return err
}

// Record — запись журнала обмена.
type Record struct {
	ID, EventID, EventType, EntityID, OnecObject, OnecRef, Status, Error string
	Attempts                                                             int32
	CreatedAt                                                            time.Time
}

// Processed — событие уже успешно выгружено (идемпотентность).
func (r *Repo) Processed(ctx context.Context, eventID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sync_log WHERE event_id=$1 AND status='sent')`, eventID).Scan(&ok)
	return ok, err
}

// Upsert фиксирует результат попытки и возвращает номер попытки.
func (r *Repo) Upsert(ctx context.Context, rec Record) (int32, error) {
	var attempts int32
	err := r.db.QueryRow(ctx, `INSERT INTO sync_log (id, event_id, event_type, entity_id, onec_object, onec_ref, status, error, attempts)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,1)
		ON CONFLICT (event_id) DO UPDATE SET onec_object=EXCLUDED.onec_object, onec_ref=EXCLUDED.onec_ref,
			status=EXCLUDED.status, error=EXCLUDED.error, attempts=sync_log.attempts+1, updated_at=now()
		RETURNING attempts`,
		rec.ID, rec.EventID, rec.EventType, rec.EntityID, rec.OnecObject, rec.OnecRef, rec.Status, rec.Error).Scan(&attempts)
	return attempts, err
}

// MarkFailed окончательно помечает событие как неуспешное.
func (r *Repo) MarkFailed(ctx context.Context, eventID string) error {
	_, err := r.db.Exec(ctx, `UPDATE sync_log SET status='failed', updated_at=now() WHERE event_id=$1`, eventID)
	return err
}

func (r *Repo) List(ctx context.Context, limit int32) ([]Record, error) {
	rows, err := r.db.Query(ctx, `SELECT id, event_id, event_type, entity_id, onec_object, onec_ref, status, error, attempts, created_at
		FROM sync_log ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []Record
	for rows.Next() {
		var rec Record
		if err := rows.Scan(&rec.ID, &rec.EventID, &rec.EventType, &rec.EntityID, &rec.OnecObject, &rec.OnecRef,
			&rec.Status, &rec.Error, &rec.Attempts, &rec.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, rec)
	}
	return res, rows.Err()
}
