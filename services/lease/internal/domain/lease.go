// Package domain — модель предметной области аренды: заявка (Application),
// договор (Lease) с графиком платежей (Payment).
package domain

import "time"

// Статусы заявки.
const (
	AppPending  = "pending"
	AppApproved = "approved"
	AppRejected = "rejected"
)

// Статусы договора.
const (
	LeaseActive     = "active"
	LeaseCompleted  = "completed"
	LeaseTerminated = "terminated"
)

// Статусы платежа. Overdue не хранится в БД — вычисляется при чтении.
const (
	PayPending = "pending"
	PayPaid    = "paid"
	PayOverdue = "overdue"
)

// Application — заявка арендатора на объект.
type Application struct {
	ID         string
	PropertyID string
	TenantID   string
	LandlordID string
	Message    string
	StartDate  time.Time
	Months     int32
	Status     string
	CreatedAt  time.Time
}

// Lease — договор аренды.
type Lease struct {
	ID            string
	Number        string
	ApplicationID string
	PropertyID    string
	TenantID      string
	LandlordID    string
	StartDate     time.Time
	EndDate       time.Time
	MonthlyRent   int64
	Deposit       int64
	Status        string
	Payments      []Payment
	CreatedAt     time.Time
}

// Payment — платёж по графику.
type Payment struct {
	ID      string
	LeaseID string
	Period  time.Time
	DueDate time.Time
	Amount  int64
	Status  string
	PaidAt  *time.Time
}

// EffectiveStatus учитывает просрочку относительно даты now.
func (p Payment) EffectiveStatus(now time.Time) string {
	if p.Status == PayPending && p.DueDate.Before(truncateDay(now)) {
		return PayOverdue
	}
	return p.Status
}

// BuildSchedule формирует помесячный график платежей: первый платёж —
// в дату начала аренды, далее в то же число каждого следующего месяца.
func BuildSchedule(leaseID string, start time.Time, months int32, rent int64, newID func() string) []Payment {
	out := make([]Payment, 0, months)
	for i := 0; i < int(months); i++ {
		due := addMonthsClamped(start, i)
		out = append(out, Payment{
			ID: newID(), LeaseID: leaseID, Amount: rent, Status: PayPending,
			Period:  time.Date(due.Year(), due.Month(), 1, 0, 0, 0, 0, time.UTC),
			DueDate: due,
		})
	}
	return out
}

func truncateDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// addMonthsClamped прибавляет месяцы, не «перескакивая» через короткий
// месяц: 31 января + 1 месяц = 28 (29) февраля, а не 3 марта.
func addMonthsClamped(t time.Time, months int) time.Time {
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, months, 0)
	lastDay := first.AddDate(0, 1, -1).Day()
	day := t.Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, time.UTC)
}
