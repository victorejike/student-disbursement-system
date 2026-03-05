package models

import (
	"time"

	"github.com/google/uuid"
)

type NotificationLog struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	NotificationID uuid.UUID `gorm:"type:uuid;index;not null" json:"notification_id"`
	EventType      string    `json:"event_type"` // attempt, success, failure, retry
	Status         string    `json:"status"`
	Response       JSON      `gorm:"type:jsonb" json:"response,omitempty"`
	Error          string    `json:"error,omitempty"`
	Duration       int64     `json:"duration_ms"` // in milliseconds
	CreatedAt      time.Time `json:"created_at"`

	// Relations
	Notification Notification `json:"notification"`
}
