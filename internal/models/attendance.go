package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AttendanceStatus string

const (
	AttendancePresent AttendanceStatus = "present"
	AttendanceAbsent  AttendanceStatus = "absent"
	AttendanceLate    AttendanceStatus = "late"
	AttendanceExcused AttendanceStatus = "excused"
)

type Attendance struct {
	ID           uuid.UUID        `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	StudentID    uuid.UUID        `gorm:"type:uuid;index:idx_student_date,unique;not null" json:"student_id"`
	Date         time.Time        `gorm:"type:date;index:idx_student_date,unique;not null" json:"date"`
	Status       AttendanceStatus `gorm:"type:varchar(20);not null" json:"status"`
	CheckInTime  *time.Time       `json:"check_in_time"`
	CheckOutTime *time.Time       `json:"check_out_time"`
	Notes        string           `json:"notes"`
	MarkedBy     uuid.UUID        `gorm:"type:uuid;not null" json:"marked_by"` // Admin/Teacher ID
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	// Relations
	Student Student `json:"student"`
	Marker  User    `gorm:"foreignKey:MarkedBy" json:"marker"`
}

func (a *Attendance) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}
