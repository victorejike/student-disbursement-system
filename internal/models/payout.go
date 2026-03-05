package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PayoutStatus string

const (
	PayoutStatusPending    PayoutStatus = "pending"
	PayoutStatusApproved   PayoutStatus = "approved"
	PayoutStatusProcessing PayoutStatus = "processing"
	PayoutStatusCompleted  PayoutStatus = "completed"
	PayoutStatusFailed     PayoutStatus = "failed"
	PayoutStatusRejected   PayoutStatus = "rejected"
	PayoutStatusCancelled  PayoutStatus = "cancelled"
)

type Payout struct {
	ID             uuid.UUID    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	BatchID        uuid.UUID    `gorm:"type:uuid;index;not null" json:"batch_id"` // Group payouts in batches
	StudentID      uuid.UUID    `gorm:"type:uuid;index;not null" json:"student_id"`
	Amount         float64      `gorm:"not null" json:"amount"`
	Month          int          `gorm:"not null" json:"month"` // Month of payout (1-12)
	Year           int          `gorm:"not null" json:"year"`
	Status         PayoutStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	AttendanceRate float64      `json:"attendance_rate"` // Percentage for the month
	EligibleDays   int          `json:"eligible_days"`
	PresentDays    int          `json:"present_days"`
	ApprovedBy     *uuid.UUID   `gorm:"type:uuid" json:"approved_by"`
	ApprovedAt     *time.Time   `json:"approved_at"`
	ProcessedAt    *time.Time   `json:"processed_at"`
	CompletedAt    *time.Time   `json:"completed_at"`
	FailureReason  string       `json:"failure_reason,omitempty"`
	Metadata       JSON         `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`

	// Relations
	Student      Student       `json:"student"`
	Approver     User          `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
	Transactions []Transaction `json:"transactions,omitempty"`
}

func (p *Payout) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

// JSON type for PostgreSQL jsonb
type JSON map[string]interface{}
