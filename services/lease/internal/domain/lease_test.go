package domain

import (
	"strconv"
	"testing"
	"time"
)

func TestBuildScheduleClampsShortMonths(t *testing.T) {
	n := 0
	id := func() string { n++; return strconv.Itoa(n) }
	start := time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
	got := BuildSchedule("L1", start, 3, 50000, id)
	want := []string{"2027-01-31", "2027-02-28", "2027-03-31"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i, p := range got {
		if d := p.DueDate.Format("2006-01-02"); d != want[i] {
			t.Errorf("payment %d due %s, want %s", i, d, want[i])
		}
		if p.Amount != 50000 || p.Status != PayPending {
			t.Errorf("payment %d: unexpected amount/status %d/%s", i, p.Amount, p.Status)
		}
	}
}

func TestEffectiveStatusOverdue(t *testing.T) {
	p := Payment{Status: PayPending, DueDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}
	if s := p.EffectiveStatus(time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)); s != PayOverdue {
		t.Errorf("got %s, want overdue", s)
	}
	if s := p.EffectiveStatus(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)); s != PayPending {
		t.Errorf("got %s, want pending on due date", s)
	}
}
