package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type QueueManager struct {
	redisClient *redis.Client
	ctx         context.Context
}

type JobType string

const (
	JobTypeSendNotification JobType = "send_notification"
	JobTypeProcessPayout    JobType = "process_payout"
	JobTypeRetryTransaction JobType = "retry_transaction"
	JobTypeGenerateSummary  JobType = "generate_summary"
	JobTypeSendEmail        JobType = "send_email"
	JobTypeSendSMS          JobType = "send_sms"
)

type Job struct {
	ID           string          `json:"id"`
	Type         JobType         `json:"type"`
	Payload      json.RawMessage `json:"payload"`
	Priority     int             `json:"priority"` // 0: low, 1: normal, 2: high
	Retries      int             `json:"retries"`
	MaxRetries   int             `json:"max_retries"`
	CreatedAt    time.Time       `json:"created_at"`
	ScheduledFor *time.Time      `json:"scheduled_for"`
}

type NotificationPayload struct {
	UserID    string `json:"user_id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Channel   string `json:"channel"`
	Recipient string `json:"recipient"`
}

type PayoutPayload struct {
	PayoutID    string                 `json:"payout_id"`
	StudentID   string                 `json:"student_id"`
	Amount      float64                `json:"amount"`
	BankDetails map[string]interface{} `json:"bank_details"`
}

func NewQueueManager(redisClient *redis.Client) *QueueManager {
	return &QueueManager{
		redisClient: redisClient,
		ctx:         context.Background(),
	}
}

func (qm *QueueManager) Enqueue(jobType JobType, payload interface{}, priority int) error {
	jobID := uuid.New().String()

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	job := Job{
		ID:         jobID,
		Type:       jobType,
		Payload:    payloadBytes,
		Priority:   priority,
		Retries:    0,
		MaxRetries: 3,
		CreatedAt:  time.Now(),
	}

	jobBytes, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to marshal job: %w", err)
	}

	// Add to different queues based on priority
	var queueKey string
	switch priority {
	case 2:
		queueKey = "queue:high"
	case 1:
		queueKey = "queue:normal"
	default:
		queueKey = "queue:low"
	}

	// Use LPUSH for stack behavior (LIFO) or RPUSH for queue behavior (FIFO)
	err = qm.redisClient.LPush(qm.ctx, queueKey, jobBytes).Err()
	if err != nil {
		return fmt.Errorf("failed to push to queue: %w", err)
	}

	// Publish event for real-time processing
	qm.redisClient.Publish(qm.ctx, "job:new", jobID)

	return nil
}

func (qm *QueueManager) Dequeue() (*Job, error) {
	// Check queues in priority order
	queues := []string{"queue:high", "queue:normal", "queue:low"}

	for _, queueKey := range queues {
		result, err := qm.redisClient.RPop(qm.ctx, queueKey).Result()
		if err == redis.Nil {
			continue
		} else if err != nil {
			return nil, err
		}

		var job Job
		if err := json.Unmarshal([]byte(result), &job); err != nil {
			// If job is corrupted, move to dead letter queue
			qm.redisClient.LPush(qm.ctx, "queue:dead", result)
			return nil, fmt.Errorf("failed to unmarshal job: %w", err)
		}

		return &job, nil
	}

	return nil, nil // No jobs available
}

func (qm *QueueManager) EnqueueDelayed(jobType JobType, payload interface{}, delay time.Duration) error {
	jobID := uuid.New().String()

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	scheduledFor := time.Now().Add(delay)

	job := Job{
		ID:           jobID,
		Type:         jobType,
		Payload:      payloadBytes,
		Priority:     1,
		Retries:      0,
		MaxRetries:   3,
		CreatedAt:    time.Now(),
		ScheduledFor: &scheduledFor,
	}

	jobBytes, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to marshal job: %w", err)
	}

	// Use sorted set for delayed jobs
	score := float64(scheduledFor.Unix())
	err = qm.redisClient.ZAdd(qm.ctx, "queue:delayed", &redis.Z{
		Score:  score,
		Member: jobBytes,
	}).Err()

	return err
}

func (qm *QueueManager) ProcessDelayedJobs() error {
	now := float64(time.Now().Unix())

	// Get all jobs that are due
	jobs, err := qm.redisClient.ZRangeByScore(qm.ctx, "queue:delayed", &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%f", now),
	}).Result()

	if err != nil {
		return err
	}

	for _, jobStr := range jobs {
		var job Job
		if err := json.Unmarshal([]byte(jobStr), &job); err != nil {
			continue
		}

		// Remove from delayed queue
		qm.redisClient.ZRem(qm.ctx, "queue:delayed", jobStr)

		// Add to normal queue
		jobBytes, _ := json.Marshal(job)
		qm.redisClient.LPush(qm.ctx, "queue:normal", jobBytes)
	}

	return nil
}

func (qm *QueueManager) RetryJob(job *Job) error {
	if job.Retries >= job.MaxRetries {
		// Move to dead letter queue after max retries
		jobBytes, _ := json.Marshal(job)
		return qm.redisClient.LPush(qm.ctx, "queue:dead", jobBytes).Err()
	}

	job.Retries++

	// Exponential backoff
	backoff := time.Duration(1<<uint(job.Retries)) * time.Second
	return qm.EnqueueDelayed(job.Type, job.Payload, backoff)
}

func (qm *QueueManager) GetQueueStats() (map[string]int64, error) {
	queues := []string{"queue:high", "queue:normal", "queue:low", "queue:delayed", "queue:dead"}
	stats := make(map[string]int64)

	for _, queue := range queues {
		size, err := qm.redisClient.LLen(qm.ctx, queue).Result()
		if err != nil {
			if err == redis.Nil {
				size = 0
			} else {
				return nil, err
			}
		}

		if queue == "queue:delayed" {
			size, err = qm.redisClient.ZCard(qm.ctx, queue).Result()
			if err != nil {
				return nil, err
			}
		}

		stats[queue] = size
	}

	return stats, nil
}

func (qm *QueueManager) ClearDeadQueue() error {
	return qm.redisClient.Del(qm.ctx, "queue:dead").Err()
}
