package models

import (
	"time"

	"github.com/google/uuid"
)

type AuditAction string

const (
	AuditActionCreate  AuditAction = "CREATE"
	AuditActionUpdate  AuditAction = "UPDATE"
	AuditActionDelete  AuditAction = "DELETE"
	AuditActionLogin   AuditAction = "LOGIN"
	AuditActionLogout  AuditAction = "LOGOUT"
	AuditActionApprove AuditAction = "APPROVE"
	AuditActionReject  AuditAction = "REJECT"
	AuditActionProcess AuditAction = "PROCESS"
)

type AuditLog struct {
	ID         uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID     *uuid.UUID  `gorm:"type:uuid;index" json:"user_id"`
	Action     AuditAction `gorm:"type:varchar(20);not null" json:"action"`
	EntityType string      `gorm:"type:varchar(50);not null" json:"entity_type"` // student, payout, etc.
	EntityID   string      `gorm:"type:varchar(50);index" json:"entity_id"`
	OldValues  JSON        `gorm:"type:jsonb" json:"old_values,omitempty"`
	NewValues  JSON        `gorm:"type:jsonb" json:"new_values,omitempty"`
	IPAddress  string      `json:"ip_address"`
	UserAgent  string      `json:"user_agent"`
	CreatedAt  time.Time   `json:"created_at"`

	// Relations
	User *User `json:"user,omitempty"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}
