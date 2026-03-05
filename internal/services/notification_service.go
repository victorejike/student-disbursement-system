package services

import (
	"bytes"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"student-disbursement-system/internal/models"
	"student-disbursement-system/internal/queue"
	"student-disbursement-system/pkg/email"
	"student-disbursement-system/pkg/sms"
)

type NotificationService struct {
	db             *gorm.DB
	queueManager   *queue.QueueManager
	sendGridClient *email.SendGridClient
	twilioClient   *sms.TwilioClient
}

func NewNotificationService(
	db *gorm.DB,
	queueManager *queue.QueueManager,
	sendGridClient *email.SendGridClient,
	twilioClient *sms.TwilioClient,
) *NotificationService {
	return &NotificationService{
		db:             db,
		queueManager:   queueManager,
		sendGridClient: sendGridClient,
		twilioClient:   twilioClient,
	}
}

func (s *NotificationService) CreateNotification(userID uuid.UUID, nType models.NotificationType, title, content string, data map[string]interface{}) (*models.Notification, error) {
	notification := &models.Notification{
		UserID:  userID,
		Type:    nType,
		Status:  models.NotificationStatusPending,
		Title:   title,
		Content: content,
		Data:    data,
	}

	if err := s.db.Create(notification).Error; err != nil {
		return nil, err
	}

	return notification, nil
}

func (s *NotificationService) SendNotification(notificationID uuid.UUID) error {
	var notification models.Notification
	if err := s.db.Preload("User").First(&notification, "id = ?", notificationID).Error; err != nil {
		return err
	}

	if notification.Status != models.NotificationStatusPending {
		return fmt.Errorf("notification is not in pending state")
	}

	// Update status to sending
	notification.Status = models.NotificationStatusPending
	s.db.Save(&notification)

	startTime := time.Now()
	var err error

	switch notification.Type {
	case models.NotificationTypeEmail:
		err = s.sendEmail(&notification)
	case models.NotificationTypeSMS:
		err = s.sendSMS(&notification)
	case models.NotificationTypeInApp:
		err = s.sendInApp(&notification)
	default:
		err = fmt.Errorf("unsupported notification type: %s", notification.Type)
	}

	duration := time.Since(startTime).Milliseconds()

	// Create log entry
	logEntry := &models.NotificationLog{
		NotificationID: notification.ID,
		EventType:      "send",
		Duration:       duration,
	}

	if err != nil {
		notification.Status = models.NotificationStatusFailed
		notification.FailureReason = err.Error()
		notification.FailedAt = &startTime
		logEntry.Status = "failed"
		logEntry.Error = err.Error()
	} else {
		notification.Status = models.NotificationStatusSent
		notification.SentAt = &startTime
		logEntry.Status = "success"
	}

	s.db.Save(&notification)
	s.db.Create(logEntry)

	return err
}

func (s *NotificationService) sendEmail(notification *models.Notification) error {
	if s.sendGridClient == nil {
		return fmt.Errorf("email client not configured")
	}

	// Get user's email
	var user models.User
	if err := s.db.First(&user, "id = ?", notification.UserID).Error; err != nil {
		return err
	}

	// Get template if available
	var template models.NotificationTemplate
	templateErr := s.db.Where("event_type = ? AND channel = ?", notification.Type, "email").First(&template).Error

	if templateErr == nil {
		// Use template
		return s.sendTemplatedEmail(notification, &user, &template)
	}

	// Send plain email
	return s.sendGridClient.SendEmail(email.EmailData{
		To:           user.Email,
		ToName:       fmt.Sprintf("%s %s", user.FirstName, user.LastName),
		Subject:      notification.Title,
		PlainContent: notification.Content,
		HTMLContent:  fmt.Sprintf("<html><body><p>%s</p></body></html>", notification.Content),
	})
}

func (s *NotificationService) sendTemplatedEmail(notification *models.Notification, user *models.User, template *models.NotificationTemplate) error {
	// Parse template
	t, err := template.New("email").Parse(template.Content)
	if err != nil {
		return err
	}

	// Prepare data
	data := make(map[string]interface{})

	// Add user data
	data["FirstName"] = user.FirstName
	data["LastName"] = user.LastName
	data["Email"] = user.Email

	// Add notification data
	for k, v := range notification.Data {
		data[k] = v
	}

	// Execute template
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return err
	}

	htmlContent := buf.String()

	return s.sendGridClient.SendEmail(email.EmailData{
		To:           user.Email,
		ToName:       fmt.Sprintf("%s %s", user.FirstName, user.LastName),
		Subject:      template.Subject,
		PlainContent: notification.Content,
		HTMLContent:  htmlContent,
	})
}

func (s *NotificationService) sendSMS(notification *models.Notification) error {
	if s.twilioClient == nil {
		return fmt.Errorf("SMS client not configured")
	}

	var user models.User
	if err := s.db.First(&user, "id = ?", notification.UserID).Error; err != nil {
		return err
	}

	return s.twilioClient.SendSMS(user.PhoneNumber, notification.Content)
}

func (s *NotificationService) sendInApp(notification *models.Notification) error {
	// In-app notifications are already stored in DB
	// Just mark as delivered
	now := time.Now()
	notification.Status = models.NotificationStatusDelivered
	notification.DeliveredAt = &now
	return s.db.Save(notification).Error
}

func (s *NotificationService) MarkAsRead(notificationID uuid.UUID) error {
	now := time.Now()
	return s.db.Model(&models.Notification{}).
		Where("id = ?", notificationID).
		Updates(map[string]interface{}{
			"status":  models.NotificationStatusRead,
			"read_at": now,
		}).Error
}

func (s *NotificationService) GetUserNotifications(userID uuid.UUID, limit, offset int) ([]models.Notification, error) {
	var notifications []models.Notification
	err := s.db.Where("user_id = ?", userID).
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error
	return notifications, err
}

func (s *NotificationService) GetUnreadCount(userID uuid.UUID) (int64, error) {
	var count int64
	err := s.db.Model(&models.Notification{}).
		Where("user_id = ? AND status IN ('sent', 'delivered')", userID).
		Count(&count).Error
	return count, err
}

func (s *NotificationService) SendPayoutNotification(userID uuid.UUID, amount float64, status string) error {
	var title, content string
	data := map[string]interface{}{
		"amount": amount,
		"status": status,
	}

	switch status {
	case "success":
		title = "Payment Successful"
		content = fmt.Sprintf("Your monthly payout of ₦%.2f has been processed successfully.", amount)
	case "failed":
		title = "Payment Failed"
		content = fmt.Sprintf("Your monthly payout of ₦%.2f could not be processed. Please update your bank details.", amount)
	default:
		title = "Payment Update"
		content = fmt.Sprintf("Your monthly payout of ₦%.2f is %s.", amount, status)
	}

	// Create email notification
	emailNotif, err := s.CreateNotification(userID, models.NotificationTypeEmail, title, content, data)
	if err != nil {
		return err
	}

	// Queue for sending
	payload := queue.NotificationPayload{
		UserID:  userID.String(),
		Type:    "payout." + status,
		Title:   title,
		Content: content,
		Channel: "email",
	}

	return s.queueManager.Enqueue(queue.JobTypeSendNotification, payload, 1)
}
