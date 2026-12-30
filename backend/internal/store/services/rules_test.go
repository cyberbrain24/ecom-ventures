package services

import (
	"testing"
	"time"
)

func TestHandoverSLAAndSlotGeneration(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := DefaultHandoverSLAEnd(start)
	if end.Month() != time.July || end.Day() != 1 {
		t.Fatalf("expected 6-month SLA end 2026-07-01, got %s", end.Format("2006-01-02"))
	}
	slots := GeneratePMSlotDates(start, end, 2)
	if len(slots) != 2 {
		t.Fatalf("expected 2 PM slots, got %d", len(slots))
	}
	if !slots[0].After(start) || !slots[1].After(slots[0]) || !slots[1].Before(end) {
		t.Fatalf("expected evenly spaced PM slots within contract window, got %+v", slots)
	}
}

func TestSLADueAtByPriority(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	if got := ComputeSLADueAt(now, PriorityUrgent, 24); got.Sub(now) != 4*time.Hour {
		t.Fatalf("expected urgent SLA capped at 4h, got %v", got.Sub(now))
	}
	if got := ComputeSLADueAt(now, PriorityHigh, 24); got.Sub(now) != 8*time.Hour {
		t.Fatalf("expected high SLA capped at 8h, got %v", got.Sub(now))
	}
	if got := ComputeSLADueAt(now, PriorityMedium, 12); got.Sub(now) != 12*time.Hour {
		t.Fatalf("expected medium SLA to respect contract 12h, got %v", got.Sub(now))
	}
}

func TestContractHealthAndActiveExpenses(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	if got := ComputeContractHealth(time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC), now, AMCStatusActive); got != AMCStatusExpired {
		t.Fatalf("expected EXPIRED, got %s", got)
	}
	if got := ComputeContractHealth(time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC), now, AMCStatusActive); got != AMCStatusExpiringSoon {
		t.Fatalf("expected EXPIRING_SOON, got %s", got)
	}
	if got := ComputeContractHealth(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), now, AMCStatusActive); got != AMCStatusActive {
		t.Fatalf("expected ACTIVE, got %s", got)
	}
	total := ComputeActiveVisitExpenses([]SiteVisitExpense{
		{Amount: 300, Status: "SUBMITTED"},
		{Amount: 450, Status: "APPROVED"},
		{Amount: 900, Status: "REVERSED"},
	})
	if total != 750 {
		t.Fatalf("expected 750 excluding REVERSED, got %.2f", total)
	}
}
