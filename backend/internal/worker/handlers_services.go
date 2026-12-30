package worker

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"time"

	storeDB "ecom-ventures/backend/internal/store/database"
)

// DhakaLocation is UTC+6 for daily 07:00 AM Bangladesh business-day maintenance sweeps.
var DhakaLocation = time.FixedZone("Asia/Dhaka", 6*60*60)

// ShouldRunDailyDhakaSweep returns true when Dhaka local time is >= 07:00 and the sweep
// has not yet been triggered for today's Dhaka date.
func ShouldRunDailyDhakaSweep(now time.Time, lastRunDate string) (bool, string) {
	dhaka := now.In(DhakaLocation)
	today := dhaka.Format("2006-01-02")
	if dhaka.Hour() < 7 || lastRunDate == today {
		return false, today
	}
	return true, today
}

// ServicesSweepSummary captures per-tenant operational counts from one daily 07:00 AM Dhaka run.
type ServicesSweepSummary struct {
	StoreSlug            string
	ExpiredContracts     int64
	ExpiringSoon         int64
	DueBillsInvoiced     int64
	UpcomingPMSlots      int64
	PendingRetentionHold int64
}

// BuildDailyServicesSweepHandler sweeps every active tenant store at 07:00 AM Dhaka:
// - Marks ended AMC/SLA contracts EXPIRED and <=30-day contracts EXPIRING_SOON.
// - Transitions due PENDING amc_bills to INVOICED.
// - Reports 7-day upcoming PM visit slots and 30-day retention release reminders.
func BuildDailyServicesSweepHandler(platformDB *sql.DB, tenantPool *storeDB.TenantPoolManager, encryptionKey []byte) JobHandlerFunc {
	return func(ctx context.Context, env *JobEnvelope) error {
		tenants, err := loadActiveTenants(ctx, platformDB)
		if err != nil {
			return err
		}
		today := time.Now().In(DhakaLocation).Format("2006-01-02")

		for _, t := range tenants {
			db, err := tenantConnection(tenantPool, t, encryptionKey)
			if err != nil {
				slog.Default().Warn("services sweep: skipping tenant (connection error)",
					slog.String("store", t.Slug),
					slog.String("error", err.Error()),
				)
				continue
			}

			var hasServices bool
			if err := db.QueryRowContext(ctx, `SELECT to_regclass('public.amc_contracts') IS NOT NULL;`).Scan(&hasServices); err != nil || !hasServices {
				continue
			}

			sum := ServicesSweepSummary{StoreSlug: t.Slug}

			if res, err := db.ExecContext(ctx, `
				UPDATE amc_contracts
				SET status = 'EXPIRED', updated_at = NOW()
				WHERE status IN ('ACTIVE', 'EXPIRING_SOON') AND end_date < $1::DATE;`, today); err == nil {
				sum.ExpiredContracts, _ = res.RowsAffected()
			}

			if res, err := db.ExecContext(ctx, `
				UPDATE amc_contracts
				SET status = 'EXPIRING_SOON', updated_at = NOW()
				WHERE status = 'ACTIVE' AND end_date >= $1::DATE AND end_date <= ($1::DATE + INTERVAL '30 days');`, today); err == nil {
				sum.ExpiringSoon, _ = res.RowsAffected()
			}

			if res, err := db.ExecContext(ctx, `
				UPDATE amc_bills
				SET status = 'INVOICED', updated_at = NOW()
				WHERE status = 'PENDING' AND due_date <= $1::DATE;`, today); err == nil {
				sum.DueBillsInvoiced, _ = res.RowsAffected()
			}

			_ = db.QueryRowContext(ctx, `
				SELECT COUNT(*) FROM amc_visit_slots
				WHERE status = 'SCHEDULED' AND scheduled_date >= $1::DATE AND scheduled_date <= ($1::DATE + INTERVAL '7 days');`,
				today).Scan(&sum.UpcomingPMSlots)

			var hasMilestones bool
			if err := db.QueryRowContext(ctx, `SELECT to_regclass('public.project_payment_milestones') IS NOT NULL;`).Scan(&hasMilestones); err == nil && hasMilestones {
				_ = db.QueryRowContext(ctx, `
					SELECT COUNT(*) FROM project_payment_milestones
					WHERE stage = 'RETENTION' AND status <> 'PAID' AND due_date IS NOT NULL AND due_date <= ($1::DATE + INTERVAL '30 days');`,
					today).Scan(&sum.PendingRetentionHold)
			}

			b, _ := json.Marshal(sum)
			slog.Default().Info("Daily 07:00 Dhaka services sweep completed",
				slog.String("store", t.Slug),
				slog.String("summary", string(b)),
			)
		}
		return nil
	}
}
