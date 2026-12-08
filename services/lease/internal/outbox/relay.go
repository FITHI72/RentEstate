// Package outbox — фоновый ретранслятор паттерна Transactional Outbox.
// Читает неопубликованные события из таблицы outbox и отправляет их в
// RabbitMQ. Если брокер недоступен, события остаются в БД и будут
// отправлены позже — данные и события не расходятся.
package outbox

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/FITHI72/rentestate/pkg/events"
)

type Relay struct {
	db       *pgxpool.Pool
	log      *slog.Logger
	amqpURL  string
	interval time.Duration

	conn *amqp.Connection
	pub  *events.Publisher
}

func NewRelay(db *pgxpool.Pool, log *slog.Logger, amqpURL string) *Relay {
	return &Relay{db: db, log: log, amqpURL: amqpURL, interval: time.Second}
}

// Run работает до отмены ctx.
func (r *Relay) Run(ctx context.Context) {
	t := time.NewTicker(r.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			r.closeConn()
			return
		case <-t.C:
			if err := r.flush(ctx); err != nil {
				r.log.Warn("outbox flush failed", "err", err)
				r.closeConn()
			}
		}
	}
}

// flush публикует пачку событий. FOR UPDATE SKIP LOCKED позволяет
// запускать несколько реплик сервиса без двойной отправки.
func (r *Relay) flush(ctx context.Context) error {
	var pubErr error
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id, event_type, payload, created_at FROM outbox
			WHERE published_at IS NULL ORDER BY created_at LIMIT 50 FOR UPDATE SKIP LOCKED`)
		if err != nil {
			return err
		}
		var batch []events.Envelope
		for rows.Next() {
			var e events.Envelope
			var payload []byte
			if err := rows.Scan(&e.ID, &e.Type, &payload, &e.OccurredAt); err != nil {
				rows.Close()
				return err
			}
			e.Payload = json.RawMessage(payload)
			batch = append(batch, e)
		}
		rows.Close()
		if len(batch) == 0 {
			return nil
		}
		if err := r.ensurePublisher(ctx); err != nil {
			return err
		}
		for _, e := range batch {
			pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := r.pub.Publish(pctx, e)
			cancel()
			if err != nil {
				// фиксируем попытку и прекращаем пачку; транзакция коммитится,
				// событие останется неопубликованным до следующего цикла
				pubErr = err
				_, uerr := tx.Exec(ctx, `UPDATE outbox SET attempts = attempts + 1, last_error = $2 WHERE id = $1`, e.ID, err.Error())
				return uerr
			}
			if _, err := tx.Exec(ctx, `UPDATE outbox SET published_at = now(), attempts = attempts + 1, last_error = NULL WHERE id = $1`, e.ID); err != nil {
				return err
			}
			r.log.Info("event published", "type", e.Type, "id", e.ID)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return pubErr
}

func (r *Relay) ensurePublisher(ctx context.Context) error {
	if r.pub != nil && r.conn != nil && !r.conn.IsClosed() {
		return nil
	}
	dctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, err := events.Dial(dctx, r.log, r.amqpURL)
	if err != nil {
		return err
	}
	pub, err := events.NewPublisher(conn)
	if err != nil {
		_ = conn.Close()
		return err
	}
	r.conn, r.pub = conn, pub
	return nil
}

func (r *Relay) closeConn() {
	if r.conn != nil {
		_ = r.conn.Close()
	}
	r.conn, r.pub = nil, nil
}
