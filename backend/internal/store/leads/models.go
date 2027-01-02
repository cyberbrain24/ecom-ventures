package leads

import (
	"encoding/json"
	"time"
)

// Lead represents a customer or B2B inquiry inside a tenant store database.
type Lead struct {
	ID                 string     `json:"id"`
	LeadCode           string     `json:"lead_code"`
	Mode               string     `json:"mode"`
	CompanyName        string     `json:"company_name"`
	ContactName        string     `json:"contact_name"`
	Phone              string     `json:"phone"`
	PhoneNormalized    string     `json:"phone_normalized"`
	Email              string     `json:"email"`
	Address            string     `json:"address"`
	Area               string     `json:"area"`
	Industry           string     `json:"industry"`
	ServiceNeeded      string     `json:"service_needed"`
	JobSize            string     `json:"job_size"`
	Timeline           string     `json:"timeline"`
	EstimatedValue     float64    `json:"estimated_value"`
	Source             string     `json:"source"`
	Status             string     `json:"status"`
	AssignedToID       string     `json:"assigned_to_id"`
	AssignedToEmail    string     `json:"assigned_to_email"`
	Notes              string     `json:"notes"`
	NextFollowupAt     *time.Time `json:"next_followup_at"`
	FollowupStep       int        `json:"followup_step"`
	FollowupPaused     bool       `json:"followup_paused"`
	AIEnabled          bool       `json:"ai_enabled"`
	AIHandoffReason    string     `json:"ai_handoff_reason"`
	UnreadCount        int        `json:"unread_count"`
	LastMessageAt      *time.Time `json:"last_message_at"`
	LastMessagePreview string     `json:"last_message_preview"`
	ConvertedOrderID   *string    `json:"converted_order_id"`
	ConvertedProjectID *string    `json:"converted_project_id"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// LeadMessage represents one omnichannel message or internal note linked to a lead.
type LeadMessage struct {
	ID                string          `json:"id"`
	LeadID            string          `json:"lead_id"`
	Channel           string          `json:"channel"`
	Direction         string          `json:"direction"`
	SenderType        string          `json:"sender_type"`
	SenderName        string          `json:"sender_name"`
	Body              string          `json:"body"`
	Attachments       json.RawMessage `json:"attachments"`
	ExternalMessageID string          `json:"external_message_id"`
	IsRead            bool            `json:"is_read"`
	CreatedAt         time.Time       `json:"created_at"`
}

// SavedReply is a reusable quick-reply template in the unified inbox.
type SavedReply struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Shortcut  string    `json:"shortcut"`
	Body      string    `json:"body"`
	Language  string    `json:"language"`
	Category  string    `json:"category"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AutomationSettings stores per-tenant leads, AI handoff, and follow-up preferences.
type AutomationSettings struct {
	StoreMode              string    `json:"store_mode"`
	AIEnabled              bool      `json:"ai_enabled"`
	AIBrandVoice           string    `json:"ai_brand_voice"`
	AIServicesSummary      string    `json:"ai_services_summary"`
	AIHandoffKeywords      []string  `json:"ai_handoff_keywords"`
	FollowupDays           []int     `json:"followup_days"`
	AutoAssignDefaultEmail string    `json:"auto_assign_default_email"`
	DailyEmailLimit        int       `json:"daily_email_limit"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// LeadKPIs aggregates pipeline counters for the Leads & Inbox header.
type LeadKPIs struct {
	TotalLeads       int     `json:"total_leads"`
	NewLeads         int     `json:"new_leads"`
	UnreadChats      int     `json:"unread_chats"`
	SiteVisits       int     `json:"site_visits"`
	QuotationsSent   int     `json:"quotations_sent"`
	WonCount         int     `json:"won_count"`
	WonValue         float64 `json:"won_value"`
	OverdueFollowups int     `json:"overdue_followups"`
	HumanTakeovers   int     `json:"human_takeovers"`
}

// DuplicateMatch describes an existing lead sharing phone, email, or company name.
type DuplicateMatch struct {
	ID          string `json:"id"`
	LeadCode    string `json:"lead_code"`
	ContactName string `json:"contact_name"`
	CompanyName string `json:"company_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	MatchedBy   string `json:"matched_by"`
}
