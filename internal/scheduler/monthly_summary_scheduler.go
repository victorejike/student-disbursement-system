package scheduler

import (
	"log"
	"time"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"student-disbursement-system/internal/models"
	"student-disbursement-system/internal/services"
)

type MonthlySummaryScheduler struct {
	cron                *cron.Cron
	summaryService      *services.SummaryService
	notificationService *services.NotificationService
	db                  *gorm.DB
}

func NewMonthlySummaryScheduler(
	summaryService *services.SummaryService,
	notificationService *services.NotificationService,
	db *gorm.DB,
) *MonthlySummaryScheduler {
	return &MonthlySummaryScheduler{
		cron:                cron.New(),
		summaryService:      summaryService,
		notificationService: notificationService,
		db:                  db,
	}
}

func (s *MonthlySummaryScheduler) Start() {
	// Schedule monthly summary on the last day of month at 11:59 PM
	_, err := s.cron.AddFunc("59 23 28-31 * *", s.generateMonthlySummary)
	if err != nil {
		log.Printf("Error scheduling monthly summary: %v", err)
	}

	s.cron.Start()
	log.Println("Monthly summary scheduler started")
}

func (s *MonthlySummaryScheduler) Stop() {
	s.cron.Stop()
	log.Println("Monthly summary scheduler stopped")
}

func (s *MonthlySummaryScheduler) generateMonthlySummary() {
	log.Println("Generating monthly summary...")

	now := time.Now()
	// Generate for current month
	month := int(now.Month())
	year := now.Year()

	// Generate summary
	summary, err := s.summaryService.GenerateMonthlySummary(month, year)
	if err != nil {
		log.Printf("Error generating monthly summary: %v", err)
		return
	}

	// Send summary to admins
	s.sendSummaryToAdmins(summary, month, year)

	log.Printf("Monthly summary generated for %d/%d", month, year)
}

func (s *MonthlySummaryScheduler) sendSummaryToAdmins(summary interface{}, month, year int) {
	var admins []models.User
	if err := s.db.Where("role = ?", models.RoleAdmin).Find(&admins).Error; err != nil {
		log.Printf("Error fetching admins: %v", err)
		return
	}

	for _, admin := range admins {
		s.notificationService.SendNotification(models.Notification{
			UserID:  admin.ID,
			Type:    models.NotificationTypeEmail,
			Title:   "Monthly Summary Report",
			Content: "Monthly summary report is ready",
			Data: models.JSON{
				"month":   month,
				"year":    year,
				"summary": summary,
			},
		})
	}
}
