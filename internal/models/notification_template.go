package models

import (
	"time"

	"github.com/google/uuid"
)

type NotificationTemplate struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EventType string    `gorm:"type:varchar(50);index:idx_event_channel,unique;not null" json:"event_type"`
	Channel   string    `gorm:"type:varchar(20);index:idx_event_channel,unique;not null" json:"channel"` // email, sms, push
	Subject   string    `json:"subject"`                                                                 // for email
	Title     string    `json:"title"`                                                                   // for push/in-app
	Content   string    `gorm:"type:text;not null" json:"content"`
	Variables JSON      `gorm:"type:jsonb" json:"variables"` // list of required variables
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
