package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TransactionStatus string

const (
	TransactionStatusInitiated TransactionStatus = "initiated"
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusSuccess   TransactionStatus = "success"
	TransactionStatusFailed    TransactionStatus = "failed"
	TransactionStatusReversed  TransactionStatus = "reversed"
)

type TransactionType string

const (
	TransactionTypePayout     TransactionType = "payout"
	TransactionTypeRefund     TransactionType = "refund"
	TransactionTypeAdjustment TransactionType = "adjustment"
)

type Transaction struct {
	ID                uuid.UUID         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	PayoutID          *uuid.UUID        `gorm:"type:uuid;index" json:"payout_id"`
	StudentID         uuid.UUID         `gorm:"type:uuid;index;not null" json:"student_id"`
	TransactionType   TransactionType   `gorm:"type:varchar(20);not null" json:"transaction_type"`
	Amount            float64           `gorm:"not null" json:"amount"`
	Currency          string            `gorm:"default:'NGN'" json:"currency"`
	Status            TransactionStatus `gorm:"type:varchar(20);default:'initiated'" json:"status"`
	Provider          string            `json:"provider"` // paystack, flutterwave, bank
	ProviderReference string            `json:"provider_reference"`
	ProviderResponse  JSON              `gorm:"type:jsonb" json:"provider_response,omitempty"`
	IdempotencyKey    string            `gorm:"uniqueIndex;size:100" json:"-"` // Prevent duplicate processing
	RetryCount        int               `gorm:"default:0" json:"retry_count"`
	LastRetryAt       *time.Time        `json:"last_retry_at"`
	CompletedAt       *time.Time        `json:"completed_at"`
	FailureReason     string            `json:"failure_reason,omitempty"`
	Metadata          JSON              `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`

	// Relations
	Student Student `json:"student"`
	Payout  *Payout `json:"payout,omitempty"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}
