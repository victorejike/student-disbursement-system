package services

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"student-disbursement-system/internal/models"
)

type FraudService struct {
	db *gorm.DB
}

type FraudCheckResult struct {
	HasFraud bool
	Flags    []*models.FraudFlag
}

func NewFraudService(db *gorm.DB) *FraudService {
	return &FraudService{db: db}
}

func (s *FraudService) CheckPayoutFraud(payout *models.Payout) (*FraudCheckResult, error) {
	result := &FraudCheckResult{
		HasFraud: false,
		Flags:    []*models.FraudFlag{},
	}

	// Check 1: Duplicate payment for same month/year
	if err := s.checkDuplicatePayment(payout, result); err != nil {
		return nil, err
	}

	// Check 2: Unusual amount (more than 2x normal)
	if err := s.checkUnusualAmount(payout, result); err != nil {
		return nil, err
	}

	// Check 3: Multiple payments in short time
	if err := s.checkMultiplePayments(payout, result); err != nil {
		return nil, err
	}

	// Check 4: Suspicious bank details
	if err := s.checkSuspiciousBankDetails(payout, result); err != nil {
		return nil, err
	}

	// Check 5: Attendance fraud (unusually high attendance)
	if err := s.checkAttendanceFraud(payout, result); err != nil {
		return nil, err
	}

	// Save fraud flags if any
	if len(result.Flags) > 0 {
		result.HasFraud = true
		for _, flag := range result.Flags {
			s.db.Create(flag)
		}
	}

	return result, nil
}

func (s *FraudService) checkDuplicatePayment(payout *models.Payout, result *FraudCheckResult) error {
	var count int64
	err := s.db.Model(&models.Payout{}).
		Where("student_id = ? AND month = ? AND year = ? AND status IN ('completed', 'processing')",
			payout.StudentID, payout.Month, payout.Year).
		Count(&count).Error

	if err != nil {
		return err
	}

	if count > 0 {
		result.Flags = append(result.Flags, &models.FraudFlag{
			StudentID:   payout.StudentID,
			PayoutID:    &payout.ID,
			FlagType:    "duplicate_payment",
			Severity:    models.FraudSeverityHigh,
			Description: "Duplicate payment for the same month/year",
			Evidence: models.JSON{
				"existing_payments_count": count,
				"month":                   payout.Month,
				"year":                    payout.Year,
			},
			DetectedBy: "system",
		})
	}

	return nil
}

func (s *FraudService) checkUnusualAmount(payout *models.Payout, result *FraudCheckResult) error {
	// Get average payment for this student
	var avgAmount float64
	err := s.db.Model(&models.Payout{}).
		Where("student_id = ? AND status = 'completed'", payout.StudentID).
		Select("AVG(amount)").Scan(&avgAmount).Error

	if err != nil {
		return err
	}

	// If amount is more than 2x the average
	if avgAmount > 0 && payout.Amount > avgAmount*2 {
		result.Flags = append(result.Flags, &models.FraudFlag{
			StudentID:   payout.StudentID,
			PayoutID:    &payout.ID,
			FlagType:    "unusual_amount",
			Severity:    models.FraudSeverityMedium,
			Description: "Payment amount significantly higher than average",
			Evidence: models.JSON{
				"current_amount": payout.Amount,
				"average_amount": avgAmount,
				"ratio":          payout.Amount / avgAmount,
			},
			DetectedBy: "system",
		})
	}

	return nil
}

func (s *FraudService) checkMultiplePayments(payout *models.Payout, result *FraudCheckResult) error {
	// Check for multiple payments within 24 hours
	var recentCount int64
	dayAgo := time.Now().Add(-24 * time.Hour)

	err := s.db.Model(&models.Payout{}).
		Where("student_id = ? AND created_at > ? AND status IN ('completed', 'processing')",
			payout.StudentID, dayAgo).
		Count(&recentCount).Error

	if err != nil {
		return err
	}

	if recentCount > 2 {
		result.Flags = append(result.Flags, &models.FraudFlag{
			StudentID:   payout.StudentID,
			PayoutID:    &payout.ID,
			FlagType:    "multiple_payments",
			Severity:    models.FraudSeverityMedium,
			Description: "Multiple payment attempts within 24 hours",
			Evidence: models.JSON{
				"recent_count": recentCount,
				"time_period":  "24h",
			},
			DetectedBy: "system",
		})
	}

	return nil
}

func (s *FraudService) checkSuspiciousBankDetails(payout *models.Payout, result *FraudCheckResult) error {
	// Check if same bank account is used for multiple students
	var student models.Student
	if err := s.db.First(&student, "id = ?", payout.StudentID).Error; err != nil {
		return err
	}

	var count int64
	err := s.db.Model(&models.Student{}).
		Where("bank_account_no = ? AND id != ?", student.BankAccountNo, student.ID).
		Count(&count).Error

	if err != nil {
		return err
	}

	if count > 0 {
		result.Flags = append(result.Flags, &models.FraudFlag{
			StudentID:   payout.StudentID,
			PayoutID:    &payout.ID,
			FlagType:    "shared_bank_account",
			Severity:    models.FraudSeverityHigh,
			Description: "Bank account shared with other students",
			Evidence: models.JSON{
				"bank_account": student.BankAccountNo,
				"shared_with":  count,
			},
			DetectedBy: "system",
		})
	}

	return nil
}

func (s *FraudService) checkAttendanceFraud(payout *models.Payout, result *FraudCheckResult) error {
	// Check for unusually high attendance (100% for many months)
	var months100Percent int64
	err := s.db.Model(&models.Payout{}).
		Where("student_id = ? AND attendance_rate >= 99.9 AND status = 'completed'", payout.StudentID).
		Count(&months100Percent).Error

	if err != nil {
		return err
	}

	if months100Percent > 6 {
		result.Flags = append(result.Flags, &models.FraudFlag{
			StudentID:   payout.StudentID,
			PayoutID:    &payout.ID,
			FlagType:    "perfect_attendance_pattern",
			Severity:    models.FraudSeverityLow,
			Description: "Unusually high attendance rate for multiple months",
			Evidence: models.JSON{
				"months_100_percent": months100Percent,
				"current_rate":       payout.AttendanceRate,
			},
			DetectedBy: "system",
		})
	}

	return nil
}

func (s *FraudService) ReviewFraudFlag(flagID uuid.UUID, reviewedBy uuid.UUID, resolution string, status models.FraudStatus) error {
	now := time.Now()
	return s.db.Model(&models.FraudFlag{}).
		Where("id = ?", flagID).
		Updates(map[string]interface{}{
			"status":      status,
			"reviewed_by": reviewedBy,
			"reviewed_at": now,
			"resolution":  resolution,
		}).Error
}

func (s *FraudService) GetActiveFraudFlags() ([]models.FraudFlag, error) {
	var flags []models.FraudFlag
	err := s.db.Preload("Student").
		Preload("Student.User").
		Where("status = ?", models.FraudStatusPending).
		Order("severity desc, created_at asc").
		Find(&flags).Error
	return flags, err
}
