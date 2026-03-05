package workers

import (
	"encoding/json"
	"log"

	"student-disbursement-system/internal/queue"
	"student-disbursement-system/internal/services"
)

type NotificationWorker struct {
	queueManager        *queue.QueueManager
	notificationService *services.NotificationService
}

func NewNotificationWorker(
	queueManager *queue.QueueManager,
	notificationService *services.NotificationService,
) *NotificationWorker {
	return &NotificationWorker{
		queueManager:        queueManager,
		notificationService: notificationService,
	}
}

func (w *NotificationWorker) Start() {
	go w.processNotifications()
}

func (w *NotificationWorker) processNotifications() {
	for {
		job, err := w.queueManager.Dequeue()
		if err != nil {
			log.Printf("Error dequeuing notification job: %v", err)
			continue
		}

		if job == nil {
			// No jobs, wait a bit
			continue
		}

		if job.Type != queue.JobTypeSendNotification {
			// Not a notification job, put it back
			w.queueManager.Enqueue(job.Type, job.Payload, job.Priority)
			continue
		}

		var payload queue.NotificationPayload
		if err := json.Unmarshal(job.Payload, &payload); err != nil {
			log.Printf("Error unmarshaling notification payload: %v", err)
			continue
		}

		// Process notification
		// This would need to be implemented based on your notification handling logic
		log.Printf("Processing notification for user %s", payload.UserID)
	}
}
