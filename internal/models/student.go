package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StudentStatus string

const (
	StatusActive    StudentStatus = "active"
	StatusInactive  StudentStatus = "inactive"
	StatusGraduated StudentStatus = "graduated"
	StatusSuspended StudentStatus = "suspended"
)

type Student struct {
	ID               uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID           uuid.UUID      `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	StudentID        string         `gorm:"uniqueIndex;not null" json:"student_id"` // External student ID
	DateOfBirth      time.Time      `json:"date_of_birth"`
	Address          string         `json:"address"`
	City             string         `json:"city"`
	State            string         `json:"state"`
	Country          string         `json:"country"`
	PostalCode       string         `json:"postal_code"`
	EmergencyContact string         `json:"emergency_contact"`
	EmergencyPhone   string         `json:"emergency_phone"`
	Program          string         `json:"program"`
	Department       string         `json:"department"`
	Level            int            `json:"level"`
	EnrollmentDate   time.Time      `json:"enrollment_date"`
	GraduationDate   *time.Time     `json:"graduation_date"`
	Status           StudentStatus  `gorm:"type:varchar(20);default:'active'" json:"status"`
	MonthlyAmount    float64        `gorm:"default:0" json:"monthly_amount"`
	BankAccountName  string         `json:"bank_account_name"`
	BankAccountNo    string         `json:"bank_account_no"`
	BankName         string         `json:"bank_name"`
	BankCode         string         `json:"bank_code"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	User         User          `json:"user"`
	Attendances  []Attendance  `json:"attendances,omitempty"`
	Payouts      []Payout      `json:"payouts,omitempty"`
	Transactions []Transaction `json:"transactions,omitempty"`
}

func (s *Student) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

func (s *Student) IsEligibleForPayout(attendancePercentage float64) bool {
	if s.Status != StatusActive {
		return false
	}
	// Minimum 80% attendance required for payout
	return attendancePercentage >= 80.0
}
