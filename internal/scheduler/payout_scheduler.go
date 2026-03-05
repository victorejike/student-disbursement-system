package scheduler

import (
	"log"
	"time"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"student-disbursement-system/internal/services"
)

type PayoutScheduler struct {
	cron          *cron.Cron
	payoutService *services.PayoutService
	db            *gorm.DB
}

func NewPayoutScheduler(payoutService *services.PayoutService, db *gorm.DB) *PayoutScheduler {
	return &PayoutScheduler{
		cron:          cron.New(),
		payoutService: payoutService,
		db:            db,
	}
}

func (s *PayoutScheduler) Start() {
	// Schedule monthly payout on the 1st of every month at 2:00 AM
	_, err := s.cron.AddFunc("0 2 1 * *", s.processMonthlyPayout)
	if err != nil {
		log.Printf("Error scheduling monthly payout: %v", err)
	}

	// Schedule daily check for pending transactions (every hour)
	_, err = s.cron.AddFunc("0 * * * *", s.checkPendingTransactions)
	if err != nil {
		log.Printf("Error scheduling transaction check: %v", err)
	}

	s.cron.Start()
	log.Println("Payout scheduler started")
}

func (s *PayoutScheduler) Stop() {
	s.cron.Stop()
	log.Println("Payout scheduler stopped")
}

func (s *PayoutScheduler) processMonthlyPayout() {
	log.Println("Starting monthly payout processing...")

	now := time.Now()
	// Process for previous month
	month := int(now.Month()) - 1
	year := now.Year()

	if month == 0 {
		month = 12
		year--
	}

	// Get system admin ID (you'd need to configure this)
	adminID, err := s.getSystemAdminID()
	if err != nil {
		log.Printf("Error getting system admin: %v", err)
		return
	}

	result, err := s.payoutService.CreatePayoutBatch(month, year, adminID)
	if err != nil {
		log.Printf("Error creating payout batch: %v", err)
		return
	}

	log.Printf("Payout batch created: %d students, total amount: %.2f",
		result.TotalStudents, result.TotalAmount)
}

func (s *PayoutScheduler) checkPendingTransactions() {
	log.Println("Checking pending transactions...")

	// This would check for transactions stuck in pending state
	// and possibly retry them
}

func (s *PayoutScheduler) getSystemAdminID() (uuid.UUID, error) {
	var admin models.User
	err := s.db.Where("role = ? AND email LIKE ?", models.RoleAdmin, "system@%").First(&admin).Error
	if err != nil {
		return uuid.Nil, err
	}
	return admin.ID, nil
}
