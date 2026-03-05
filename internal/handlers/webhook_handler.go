package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"student-disbursement-system/internal/models"
)

type WebhookHandler struct {
	db *gorm.DB
}

type PaystackWebhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		Reference        string `json:"reference"`
		Status           string `json:"status"`
		Amount           int    `json:"amount"`
		Currency         string `json:"currency"`
		TransferCode     string `json:"transfer_code"`
		Id               int    `json:"id"`
		CompleteMessage  string `json:"complete_message"`
		RequiresApproval bool   `json:"requires_approval"`
		IsApproved       bool   `json:"is_approved"`
		GatewayResponse  string `json:"gateway_response"`
	} `json:"data"`
}

type FlutterwaveWebhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		Id                int     `json:"id"`
		TxRef             string  `json:"tx_ref"`
		FlwRef            string  `json:"flw_ref"`
		DeviceFingerprint string  `json:"device_fingerprint"`
		Amount            float64 `json:"amount"`
		Currency          string  `json:"currency"`
		ChargedAmount     float64 `json:"charged_amount"`
		AppFee            float64 `json:"app_fee"`
		MerchantFee       float64 `json:"merchant_fee"`
		ProcessorResponse string  `json:"processor_response"`
		AuthModel         string  `json:"auth_model"`
		IP                string  `json:"ip"`
		Narration         string  `json:"narration"`
		Status            string  `json:"status"`
		PaymentType       string  `json:"payment_type"`
		CreatedAt         string  `json:"created_at"`
		AccountId         int     `json:"account_id"`
		Customer          struct {
			Id          int    `json:"id"`
			Name        string `json:"name"`
			PhoneNumber string `json:"phone_number"`
			Email       string `json:"email"`
		} `json:"customer"`
	} `json:"data"`
}

func NewWebhookHandler(db *gorm.DB) *WebhookHandler {
	return &WebhookHandler{
		db: db,
	}
}

// HandlePaystackWebhook handles incoming webhooks from Paystack
// @Summary Paystack webhook
// @Tags Webhooks
// @Accept json
// @Produce json
// @Param payload body PaystackWebhookPayload true "Webhook payload"
// @Success 200 {object} SuccessResponse
// @Router /webhook/paystack [post]
func (h *WebhookHandler) HandlePaystackWebhook(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Request",
			Message: "Failed to read request body",
		})
		return
	}

	// Verify webhook signature (implement based on Paystack documentation)
	// signature := c.GetHeader("x-paystack-signature")

	var payload PaystackWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Payload",
			Message: err.Error(),
		})
		return
	}

	// Find transaction by provider reference
	var transaction models.Transaction
	if err := h.db.Where("provider_reference = ?", payload.Data.Reference).First(&transaction).Error; err != nil {
		// Try to find by transfer code
		if err := h.db.Where("provider_response->>'transfer_code' = ?", payload.Data.TransferCode).First(&transaction).Error; err != nil {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Not Found",
				Message: "Transaction not found",
			})
			return
		}
	}

	// Update transaction based on event
	switch payload.Event {
	case "transfer.success":
		transaction.Status = models.TransactionStatusSuccess
		transaction.CompletedAt = &[]time.Time{time.Now()}[0]

		// Update associated payout
		if transaction.PayoutID != nil {
			h.db.Model(&models.Payout{}).Where("id = ?", transaction.PayoutID).Updates(map[string]interface{}{
				"status":       models.PayoutStatusCompleted,
				"completed_at": time.Now(),
			})
		}

	case "transfer.failed":
		transaction.Status = models.TransactionStatusFailed
		transaction.FailureReason = payload.Data.CompleteMessage

		if transaction.PayoutID != nil {
			h.db.Model(&models.Payout{}).Where("id = ?", transaction.PayoutID).Updates(map[string]interface{}{
				"status":         models.PayoutStatusFailed,
				"failure_reason": payload.Data.CompleteMessage,
			})
		}

	case "transfer.reversed":
		transaction.Status = models.TransactionStatusReversed

		if transaction.PayoutID != nil {
			h.db.Model(&models.Payout{}).Where("id = ?", transaction.PayoutID).Update("status", models.PayoutStatusFailed)
		}
	}

	transaction.ProviderResponse = models.JSON{
		"webhook_event": payload.Event,
		"data":          payload.Data,
	}

	h.db.Save(&transaction)

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Webhook processed successfully",
	})
}

// HandleFlutterwaveWebhook handles incoming webhooks from Flutterwave
// @Summary Flutterwave webhook
// @Tags Webhooks
// @Accept json
// @Produce json
// @Param payload body FlutterwaveWebhookPayload true "Webhook payload"
// @Success 200 {object} SuccessResponse
// @Router /webhook/flutterwave [post]
func (h *WebhookHandler) HandleFlutterwaveWebhook(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Request",
			Message: "Failed to read request body",
		})
		return
	}

	// Verify webhook signature (implement based on Flutterwave documentation)
	// signature := c.GetHeader("verif-hash")

	var payload FlutterwaveWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Payload",
			Message: err.Error(),
		})
		return
	}

	// Find transaction by provider reference
	var transaction models.Transaction
	if err := h.db.Where("provider_reference = ?", payload.Data.TxRef).First(&transaction).Error; err != nil {
		// Try to find by FlwRef
		if err := h.db.Where("provider_reference = ?", payload.Data.FlwRef).First(&transaction).Error; err != nil {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Not Found",
				Message: "Transaction not found",
			})
			return
		}
	}

	// Update transaction based on event
	switch payload.Event {
	case "transfer.completed":
		if payload.Data.Status == "SUCCESSFUL" {
			transaction.Status = models.TransactionStatusSuccess
			transaction.CompletedAt = &[]time.Time{time.Now()}[0]

			if transaction.PayoutID != nil {
				h.db.Model(&models.Payout{}).Where("id = ?", transaction.PayoutID).Updates(map[string]interface{}{
					"status":       models.PayoutStatusCompleted,
					"completed_at": time.Now(),
				})
			}
		} else {
			transaction.Status = models.TransactionStatusFailed
			transaction.FailureReason = payload.Data.ProcessorResponse

			if transaction.PayoutID != nil {
				h.db.Model(&models.Payout{}).Where("id = ?", transaction.PayoutID).Updates(map[string]interface{}{
					"status":         models.PayoutStatusFailed,
					"failure_reason": payload.Data.ProcessorResponse,
				})
			}
		}
	}

	transaction.ProviderResponse = models.JSON{
		"webhook_event": payload.Event,
		"data":          payload.Data,
	}

	h.db.Save(&transaction)

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Webhook processed successfully",
	})
}
