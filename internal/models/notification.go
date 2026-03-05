package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NotificationType string

const (
	NotificationTypeEmail NotificationType = "email"
	NotificationTypeSMS   NotificationType = "sms"
	NotificationTypePush  NotificationType = "push"
	NotificationTypeInApp NotificationType = "in_app"
)

type NotificationStatus string

const (
	NotificationStatusPending   NotificationStatus = "pending"
	NotificationStatusSent      NotificationStatus = "sent"
	NotificationStatusDelivered NotificationStatus = "delivered"
	NotificationStatusRead      NotificationStatus = "read"
	NotificationStatusFailed    NotificationStatus = "failed"
)

type Notification struct {
	ID            uuid.UUID          `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID          `gorm:"type:uuid;index;not null" json:"user_id"`
	Type          NotificationType   `gorm:"type:varchar(20);not null" json:"type"`
	Status        NotificationStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	Title         string             `gorm:"not null" json:"title"`
	Content       string             `gorm:"type:text;not null" json:"content"`
	Data          JSON               `gorm:"type:jsonb" json:"data,omitempty"`
	Channel       string             `json:"channel"`   // email, sms, push
	Recipient     string             `json:"recipient"` // email address or phone number
	SentAt        *time.Time         `json:"sent_at"`
	DeliveredAt   *time.Time         `json:"delivered_at"`
	ReadAt        *time.Time         `json:"read_at"`
	FailedAt      *time.Time         `json:"failed_at"`
	FailureReason string             `json:"failure_reason,omitempty"`
	RetryCount    int                `gorm:"default:0" json:"retry_count"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`

	// Relations
	User User `json:"user"`
}

func (n *Notification) BeforeCreate(tx *gorm.DB) error {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	return nil
}
