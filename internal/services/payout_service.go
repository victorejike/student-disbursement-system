package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"student-disbursement-system/internal/models"
	"student-disbursement-system/internal/queue"
	"student-disbursement-system/pkg/payment"
)

type PayoutService struct {
	db                *gorm.DB
	queueManager      *queue.QueueManager
	paystackClient    *payment.PaystackClient
	flutterwaveClient *payment.FlutterwaveClient
	bankBulkClient    *payment.BankBulkClient
	fraudService      *FraudService
}

type PayoutBatchResult struct {
	BatchID         uuid.UUID
	TotalAmount     float64
	TotalStudents   int
	SuccessfulCount int
	FailedCount     int
	Payouts         []*models.Payout
}

func NewPayoutService(
	db *gorm.DB,
	queueManager *queue.QueueManager,
	paystackClient *payment.PaystackClient,
	flutterwaveClient *payment.FlutterwaveClient,
	bankBulkClient *payment.BankBulkClient,
	fraudService *FraudService,
) *PayoutService {
	return &PayoutService{
		db:                db,
		queueManager:      queueManager,
		paystackClient:    paystackClient,
		flutterwaveClient: flutterwaveClient,
		bankBulkClient:    bankBulkClient,
		fraudService:      fraudService,
	}
}

func (s *PayoutService) CreatePayoutBatch(month, year int, approvedBy uuid.UUID) (*PayoutBatchResult, error) {
	// Start transaction
	tx := s.db.Begin()

	// Get eligible students
	var students []models.Student
	if err := tx.Where("status = ?", models.StatusActive).Find(&students).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if len(students) == 0 {
		tx.Rollback()
		return nil, errors.New("no eligible students found")
	}

	batchID := uuid.New()
	var payouts []*models.Payout
	var totalAmount float64

	for _, student := range students {
		// Get attendance for the month
		attendanceSummary, err := s.getStudentAttendanceSummary(student.ID, month, year)
		if err != nil {
			continue
		}

		// Check eligibility
		if !student.IsEligibleForPayout(attendanceSummary["percentage"].(float64)) {
			continue
		}

		// Create payout record
		payout := &models.Payout{
			BatchID:        batchID,
			StudentID:      student.ID,
			Amount:         student.MonthlyAmount,
			Month:          month,
			Year:           year,
			Status:         models.PayoutStatusPending,
			AttendanceRate: attendanceSummary["percentage"].(float64),
			EligibleDays:   attendanceSummary["total_days"].(int),
			PresentDays:    attendanceSummary["present_days"].(int) + attendanceSummary["late_days"].(int),
		}

		if err := tx.Create(payout).Error; err != nil {
			tx.Rollback()
			return nil, err
		}

		payouts = append(payouts, payout)
		totalAmount += student.MonthlyAmount
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	result := &PayoutBatchResult{
		BatchID:         batchID,
		TotalAmount:     totalAmount,
		TotalStudents:   len(payouts),
		SuccessfulCount: 0,
		FailedCount:     0,
		Payouts:         payouts,
	}

	// Queue payouts for processing
	for _, payout := range payouts {
		payload := queue.PayoutPayload{
			PayoutID:  payout.ID.String(),
			StudentID: payout.StudentID.String(),
			Amount:    payout.Amount,
		}
		s.queueManager.Enqueue(queue.JobTypeProcessPayout, payload, 1)
	}

	return result, nil
}

func (s *PayoutService) ProcessPayout(payoutID uuid.UUID) error {
	var payout models.Payout
	if err := s.db.Preload("Student").First(&payout, "id = ?", payoutID).Error; err != nil {
		return err
	}

	if payout.Status != models.PayoutStatusPending {
		return fmt.Errorf("payout is not in pending state: %s", payout.Status)
	}

	// Update status to processing
	payout.Status = models.PayoutStatusProcessing
	now := time.Now()
	payout.ProcessedAt = &now
	s.db.Save(&payout)

	// Check for fraud
	fraudCheck, err := s.fraudService.CheckPayoutFraud(&payout)
	if err != nil {
		return err
	}

	if fraudCheck.HasFraud {
		payout.Status = models.PayoutStatusRejected
		payout.FailureReason = "Flagged by fraud detection"
		s.db.Save(&payout)
		return fmt.Errorf("payout flagged for fraud: %v", fraudCheck.Flags)
	}

	// Process payment based on available gateway
	transaction, err := s.initiatePayment(&payout)
	if err != nil {
		payout.Status = models.PayoutStatusFailed
		payout.FailureReason = err.Error()
		s.db.Save(&payout)

		// Queue for retry
		s.queueManager.EnqueueDelayed(queue.JobTypeRetryTransaction, map[string]interface{}{
			"payout_id": payout.ID.String(),
		}, time.Minute*5)

		return err
	}

	// Update payout status
	payout.Status = models.PayoutStatusCompleted
	payout.CompletedAt = &now
	s.db.Save(&payout)

	// Queue notifications
	notificationPayload := queue.NotificationPayload{
		UserID:    payout.Student.UserID.String(),
		Type:      "payout.success",
		Title:     "Payment Successful",
		Content:   fmt.Sprintf("Your payment of ₦%.2f has been processed successfully.", payout.Amount),
		Channel:   "email",
		Recipient: payout.Student.User.Email,
	}
	s.queueManager.Enqueue(queue.JobTypeSendNotification, notificationPayload, 1)

	return nil
}

func (s *PayoutService) initiatePayment(payout *models.Payout) (*models.Transaction, error) {
	// Generate idempotency key
	idempotencyKey := fmt.Sprintf("payout_%s_%d", payout.ID.String(), time.Now().UnixNano())

	transaction := &models.Transaction{
		PayoutID:        &payout.ID,
		StudentID:       payout.StudentID,
		TransactionType: models.TransactionTypePayout,
		Amount:          payout.Amount,
		Status:          models.TransactionStatusInitiated,
		IdempotencyKey:  idempotencyKey,
	}

	if err := s.db.Create(transaction).Error; err != nil {
		return nil, err
	}

	// Try Paystack first
	if s.paystackClient != nil {
		return s.processWithPaystack(payout, transaction)
	}

	// Fallback to Flutterwave
	if s.flutterwaveClient != nil {
		return s.processWithFlutterwave(payout, transaction)
	}

	// Fallback to bank bulk transfer
	if s.bankBulkClient != nil {
		return s.processWithBankBulk(payout, transaction)
	}

	return nil, errors.New("no payment gateway available")
}

func (s *PayoutService) processWithPaystack(payout *models.Payout, transaction *models.Transaction) (*models.Transaction, error) {
	// Create transfer recipient if not exists
	recipientCode, err := s.paystackClient.CreateTransferRecipient(&payout.Student)
	if err != nil {
		transaction.Status = models.TransactionStatusFailed
		transaction.FailureReason = err.Error()
		s.db.Save(transaction)
		return nil, err
	}

	// Initiate transfer
	reference := fmt.Sprintf("PAYOUT_%s_%d", payout.ID.String(), time.Now().UnixNano())
	transfer, err := s.paystackClient.InitiateTransfer(payout.Amount, recipientCode, reference, "Monthly Student Payout")
	if err != nil {
		transaction.Status = models.TransactionStatusFailed
		transaction.FailureReason = err.Error()
		s.db.Save(transaction)
		return nil, err
	}

	// Update transaction
	transaction.Status = models.TransactionStatusPending
	transaction.Provider = "paystack"
	transaction.ProviderReference = transfer.Reference
	transaction.ProviderResponse = models.JSON{
		"transfer_code": transfer.TransferCode,
		"status":        transfer.Status,
	}
	s.db.Save(transaction)

	return transaction, nil
}

func (s *PayoutService) processWithFlutterwave(payout *models.Payout, transaction *models.Transaction) (*models.Transaction, error) {
	reference := fmt.Sprintf("PAYOUT_%s_%d", payout.ID.String(), time.Now().UnixNano())

	transferID, err := s.flutterwaveClient.InitiateTransfer(&payout.Student, payout.Amount, reference, "Monthly Student Payout")
	if err != nil {
		transaction.Status = models.TransactionStatusFailed
		transaction.FailureReason = err.Error()
		s.db.Save(transaction)
		return nil, err
	}

	transaction.Status = models.TransactionStatusPending
	transaction.Provider = "flutterwave"
	transaction.ProviderReference = transferID
	s.db.Save(transaction)

	return transaction, nil
}

func (s *PayoutService) processWithBankBulk(payout *models.Payout, transaction *models.Transaction) (*models.Transaction, error) {
	// Implementation for bulk bank transfer
	// This would typically be part of a batch, not single payout
	return nil, errors.New("bulk transfer not implemented for single payout")
}

func (s *PayoutService) getStudentAttendanceSummary(studentID uuid.UUID, month, year int) (map[string]interface{}, error) {
	var result struct {
		TotalDays   int
		PresentDays int
		LateDays    int
		AbsentDays  int
		ExcusedDays int
		Percentage  float64
	}

	query := `
        SELECT 
            COUNT(*) as total_days,
            SUM(CASE WHEN status = 'present' THEN 1 ELSE 0 END) as present_days,
            SUM(CASE WHEN status = 'late' THEN 1 ELSE 0 END) as late_days,
            SUM(CASE WHEN status = 'absent' THEN 1 ELSE 0 END) as absent_days,
            SUM(CASE WHEN status = 'excused' THEN 1 ELSE 0 END) as excused_days,
            (SUM(CASE WHEN status IN ('present', 'late') THEN 1 ELSE 0 END)::float / COUNT(*)::float) * 100 as percentage
        FROM attendances
        WHERE student_id = $1 
        AND EXTRACT(MONTH FROM date) = $2 
        AND EXTRACT(YEAR FROM date) = $3
    `

	if err := s.db.Raw(query, studentID, month, year).Scan(&result).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_days":   result.TotalDays,
		"present_days": result.PresentDays,
		"late_days":    result.LateDays,
		"absent_days":  result.AbsentDays,
		"excused_days": result.ExcusedDays,
		"percentage":   result.Percentage,
	}, nil
}

func (s *PayoutService) GetPayoutsByBatch(batchID uuid.UUID) ([]models.Payout, error) {
	var payouts []models.Payout
	err := s.db.Preload("Student").Preload("Student.User").
		Where("batch_id = ?", batchID).
		Find(&payouts).Error
	return payouts, err
}

func (s *PayoutService) GetPayoutsByStudent(studentID uuid.UUID) ([]models.Payout, error) {
	var payouts []models.Payout
	err := s.db.Where("student_id = ?", studentID).
		Order("year desc, month desc").
		Find(&payouts).Error
	return payouts, err
}

func (s *PayoutService) ApprovePayout(payoutID uuid.UUID, approvedBy uuid.UUID) error {
	return s.db.Model(&models.Payout{}).
		Where("id = ? AND status = ?", payoutID, models.PayoutStatusPending).
		Updates(map[string]interface{}{
			"status":      models.PayoutStatusApproved,
			"approved_by": approvedBy,
			"approved_at": time.Now(),
		}).Error
}

func (s *PayoutService) RejectPayout(payoutID uuid.UUID, approvedBy uuid.UUID, reason string) error {
	return s.db.Model(&models.Payout{}).
		Where("id = ? AND status = ?", payoutID, models.PayoutStatusPending).
		Updates(map[string]interface{}{
			"status":         models.PayoutStatusRejected,
			"approved_by":    approvedBy,
			"approved_at":    time.Now(),
			"failure_reason": reason,
		}).Error
}

func (s *PayoutService) GetPayoutStatistics(month, year int) (map[string]interface{}, error) {
	var result struct {
		TotalPayouts    int     `json:"total_payouts"`
		TotalAmount     float64 `json:"total_amount"`
		CompletedCount  int     `json:"completed_count"`
		CompletedAmount float64 `json:"completed_amount"`
		FailedCount     int     `json:"failed_count"`
		PendingCount    int     `json:"pending_count"`
	}

	query := `
        SELECT 
            COUNT(*) as total_payouts,
            COALESCE(SUM(amount), 0) as total_amount,
            SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END) as completed_count,
            COALESCE(SUM(CASE WHEN status = 'completed' THEN amount ELSE 0 END), 0) as completed_amount,
            SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) as failed_count,
            SUM(CASE WHEN status IN ('pending', 'approved', 'processing') THEN 1 ELSE 0 END) as pending_count
        FROM payouts
        WHERE month = $1 AND year = $2
    `

	if err := s.db.Raw(query, month, year).Scan(&result).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_payouts":    result.TotalPayouts,
		"total_amount":     result.TotalAmount,
		"completed_count":  result.CompletedCount,
		"completed_amount": result.CompletedAmount,
		"failed_count":     result.FailedCount,
		"pending_count":    result.PendingCount,
		"success_rate":     float64(result.CompletedCount) / float64(result.TotalPayouts) * 100,
	}, nil
}
