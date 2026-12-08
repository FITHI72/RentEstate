// Package events — асинхронный обмен доменными событиями через RabbitMQ.
// Используется topic-exchange "rentestate.events": издатель указывает
// тип события как routing key, подписчики создают свои очереди и
// привязывают их к нужным типам (паттерн Publish/Subscribe).
package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Exchange — общий обменник доменных событий системы.
const Exchange = "rentestate.events"

// Типы событий (routing keys).
const (
	LeaseSigned = "lease.signed" // заявка одобрена, договор аренды заключён
	PaymentPaid = "payment.paid" // арендатор оплатил платёж по графику
)

// Envelope — конверт события.
type Envelope struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

// LeaseSignedPayload — данные события lease.signed.
type LeaseSignedPayload struct {
	LeaseID       string `json:"lease_id"`
	Number        string `json:"number"`
	PropertyID    string `json:"property_id"`
	PropertyTitle string `json:"property_title"`
	TenantID      string `json:"tenant_id"`
	LandlordID    string `json:"landlord_id"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
	MonthlyRent   int64  `json:"monthly_rent"`
	Deposit       int64  `json:"deposit"`
}

// PaymentPaidPayload — данные события payment.paid.
type PaymentPaidPayload struct {
	PaymentID   string `json:"payment_id"`
	LeaseID     string `json:"lease_id"`
	LeaseNumber string `json:"lease_number"`
	TenantID    string `json:"tenant_id"`
	Period      string `json:"period"`
	Amount      int64  `json:"amount"`
	PaidAt      string `json:"paid_at"`
}

// Dial подключается к RabbitMQ с повторными попытками и объявляет exchange.
func Dial(ctx context.Context, log *slog.Logger, url string) (*amqp.Connection, error) {
	var lastErr error
	for attempt := 1; attempt <= 30; attempt++ {
		conn, err := amqp.Dial(url)
		if err == nil {
			ch, err := conn.Channel()
			if err == nil {
				err = ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil)
				_ = ch.Close()
			}
			if err == nil {
				return conn, nil
			}
			_ = conn.Close()
		}
		lastErr = err
		log.Warn("rabbitmq is not ready, retrying", "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, fmt.Errorf("connect rabbitmq: %w", lastErr)
}

// Publisher публикует события с подтверждением доставки брокером.
type Publisher struct {
	ch *amqp.Channel
}

// NewPublisher открывает канал в режиме publisher confirms.
func NewPublisher(conn *amqp.Connection) (*Publisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	if err := ch.Confirm(false); err != nil {
		return nil, err
	}
	return &Publisher{ch: ch}, nil
}

// Publish отправляет уже сериализованный конверт и ждёт подтверждения.
func (p *Publisher) Publish(ctx context.Context, env Envelope) error {
	body, err := json.Marshal(env)
	if err != nil {
		return err
	}
	conf, err := p.ch.PublishWithDeferredConfirmWithContext(ctx, Exchange, env.Type, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    env.ID,
		Type:         env.Type,
		Timestamp:    env.OccurredAt,
		Body:         body,
	})
	if err != nil {
		return err
	}
	ok, err := conf.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("broker nacked message %s", env.ID)
	}
	return nil
}

// Handler обрабатывает событие; ошибка приводит к повторной доставке.
type Handler func(ctx context.Context, env Envelope) error

// Consume объявляет долговечную очередь queue, привязывает её к типам
// событий keys и обрабатывает сообщения до отмены ctx. Подтверждение
// (ack) отправляется только после успешной обработки — гарантия
// доставки «как минимум один раз».
func Consume(ctx context.Context, log *slog.Logger, conn *amqp.Connection, queue string, keys []string, h Handler) error {
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		return err
	}
	for _, k := range keys {
		if err := ch.QueueBind(queue, k, Exchange, false, nil); err != nil {
			return err
		}
	}
	if err := ch.Qos(10, 0, false); err != nil {
		return err
	}
	msgs, err := ch.ConsumeWithContext(ctx, queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	log.Info("consuming events", "queue", queue, "keys", keys)
	for {
		select {
		case <-ctx.Done():
			return nil
		case m, ok := <-msgs:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}
			var env Envelope
			if err := json.Unmarshal(m.Body, &env); err != nil {
				log.Error("bad event, dropping", "err", err)
				_ = m.Nack(false, false)
				continue
			}
			if err := h(ctx, env); err != nil {
				log.Error("event handling failed, will retry", "type", env.Type, "id", env.ID, "err", err)
				time.Sleep(2 * time.Second) // простая задержка перед повтором
				_ = m.Nack(false, true)
				continue
			}
			_ = m.Ack(false)
		}
	}
}

// RunConsumer поддерживает подписку: при обрыве соединения с брокером
// переподключается и продолжает потребление, пока не отменён ctx.
func RunConsumer(ctx context.Context, log *slog.Logger, url, queue string, keys []string, h Handler) {
	for ctx.Err() == nil {
		conn, err := Dial(ctx, log, url)
		if err != nil {
			log.Error("consumer dial failed", "err", err)
			continue
		}
		if err := Consume(ctx, log, conn, queue, keys, h); err != nil {
			log.Warn("consumer stopped, reconnecting", "err", err)
		}
		_ = conn.Close()
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}
