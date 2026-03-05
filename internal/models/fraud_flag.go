package models

import (
	"time"

	"github.com/google/uuid"
)

type FraudSeverity string

const (
	FraudSeverityLow      FraudSeverity = "low"
	FraudSeverityMedium   FraudSeverity = "medium"
	FraudSeverityHigh     FraudSeverity = "high"
	FraudSeverityCritical FraudSeverity = "critical"
)

type FraudStatus string

const (
	FraudStatusPending  FraudStatus = "pending"
	FraudStatusReviewed FraudStatus = "reviewed"
	FraudStatusResolved FraudStatus = "resolved"
	FraudStatusFalse    FraudStatus = "false_positive"
)

type FraudFlag struct {
	ID          uuid.UUID     `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	StudentID   uuid.UUID     `gorm:"type:uuid;index;not null" json:"student_id"`
	PayoutID    *uuid.UUID    `gorm:"type:uuid;index" json:"payout_id"`
	FlagType    string        `gorm:"type:varchar(50);not null" json:"flag_type"` // duplicate_payment, unusual_amount, etc.
	Severity    FraudSeverity `gorm:"type:varchar(20);not null" json:"severity"`
	Status      FraudStatus   `gorm:"type:varchar(20);default:'pending'" json:"status"`
	Description string        `json:"description"`
	Evidence    JSON          `gorm:"type:jsonb" json:"evidence"`
	DetectedBy  string        `json:"detected_by"` // system or admin ID
	ReviewedBy  *uuid.UUID    `gorm:"type:uuid" json:"reviewed_by"`
	ReviewedAt  *time.Time    `json:"reviewed_at"`
	Resolution  string        `json:"resolution"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`

	// Relations
	Student  Student `json:"student"`
	Payout   *Payout `json:"payout,omitempty"`
	Reviewer *User   `gorm:"foreignKey:ReviewedBy" json:"reviewer,omitempty"`
}
