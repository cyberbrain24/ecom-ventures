package services

import (
	"strings"
	"time"
)

// DefaultHandoverSLAEnd returns the end date for the standard 6-month post-handover SLA.
func DefaultHandoverSLAEnd(handoverDate time.Time) time.Time {
	return handoverDate.AddDate(0, 6, 0)
}

// ComputeSLADueAt calculates a ticket's SLA response deadline based on priority and contract hours.
func ComputeSLADueAt(createdAt time.Time, priority TicketPriority, responseSLAHours int) time.Time {
	if responseSLAHours <= 0 {
		responseSLAHours = 24
	}
	hours := responseSLAHours
	switch priority {
	case PriorityUrgent:
		if hours > 4 {
			hours = 4
		}
	case PriorityHigh:
		if hours > 8 {
			hours = 8
		}
	}
	return createdAt.Add(time.Duration(hours) * time.Hour)
}

// GeneratePMSlotDates evenly distributes included preventive maintenance visit dates across [start, end].
func GeneratePMSlotDates(startDate, endDate time.Time, count int) []time.Time {
	if count <= 0 || endDate.Before(startDate) {
		return nil
	}
	totalDays := int(endDate.Sub(startDate).Hours() / 24)
	if totalDays <= 0 {
		dates := make([]time.Time, count)
		for i := 0; i < count; i++ {
			dates[i] = startDate
		}
		return dates
	}
	dates := make([]time.Time, 0, count)
	for i := 1; i <= count; i++ {
		offset := (totalDays * i) / (count + 1)
		dates = append(dates, startDate.AddDate(0, 0, offset))
	}
	return dates
}

// ComputeContractHealth classifies an active contract as EXPIRED or EXPIRING_SOON (<= 30 days).
func ComputeContractHealth(endDate, now time.Time, current AMCStatus) AMCStatus {
	if current == AMCStatusCancelled || current == AMCStatusRenewed || current == AMCStatusDraft {
		return current
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	end := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 0, 0, 0, 0, time.UTC)
	if end.Before(today) {
		return AMCStatusExpired
	}
	if end.Sub(today) <= 30*24*time.Hour {
		return AMCStatusExpiringSoon
	}
	return AMCStatusActive
}

// ComputeActiveVisitExpenses sums site visit expenses excluding REVERSED rows.
func ComputeActiveVisitExpenses(expenses []SiteVisitExpense) float64 {
	var total float64
	for _, e := range expenses {
		if e.Status == "REVERSED" {
			continue
		}
		total += e.Amount
	}
	return total
}

// HasAllServicesAccess reports whether a role can approve or reverse financial expenses.
func HasAllServicesAccess(role string) bool {
	switch strings.ToUpper(strings.TrimSpace(role)) {
	case "SUPER_ADMIN", "STORE_OWNER", "STORE_ADMIN":
		return true
	default:
		return false
	}
}
