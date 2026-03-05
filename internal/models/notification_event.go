package models

import (
	"time"

	"github.com/google/uuid"
)

type NotificationEvent struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EventType   string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"event_type"` // payout.success, payout.failed, etc.
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
