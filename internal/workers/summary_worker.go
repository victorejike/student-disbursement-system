package workers

import (
	"log"
	"time"

	"student-disbursement-system/internal/queue"
	"student-disbursement-system/internal/services"
)

type SummaryWorker struct {
	queueManager   *queue.QueueManager
	summaryService *services.SummaryService
}

func NewSummaryWorker(
	queueManager *queue.QueueManager,
	summaryService *services.SummaryService,
) *SummaryWorker {
	return &SummaryWorker{
		queueManager:   queueManager,
		summaryService: summaryService,
	}
}

func (w *SummaryWorker) Start() {
	go w.processSummaries()
}

func (w *SummaryWorker) processSummaries() {
	for {
		job, err := w.queueManager.Dequeue()
		if err != nil {
			log.Printf("Error dequeuing summary job: %v", err)
			continue
		}

		if job == nil {
			time.Sleep(5 * time.Second)
			continue
		}

		if job.Type != queue.JobTypeGenerateSummary {
			w.queueManager.Enqueue(job.Type, job.Payload, job.Priority)
			continue
		}

		log.Println("Generating monthly summary...")
		// Implement summary generation logic
		// This would generate reports for the previous month
	}
}
