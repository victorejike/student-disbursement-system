package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"student-disbursement-system/internal/services"
)

type PayoutHandler struct {
	payoutService *services.PayoutService
}

type CreatePayoutBatchRequest struct {
	Month int `json:"month" binding:"required,min=1,max=12"`
	Year  int `json:"year" binding:"required,min=2020"`
}

type ApprovePayoutRequest struct {
	PayoutIDs []string `json:"payout_ids" binding:"required,min=1,dive,uuid"`
}

type RejectPayoutRequest struct {
	PayoutIDs []string `json:"payout_ids" binding:"required,min=1,dive,uuid"`
	Reason    string   `json:"reason" binding:"required"`
}

func NewPayoutHandler(payoutService *services.PayoutService) *PayoutHandler {
	return &PayoutHandler{
		payoutService: payoutService,
	}
}

// CreatePayoutBatch handles creating a new payout batch
// @Summary Create payout batch
// @Tags Payouts
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreatePayoutBatchRequest true "Batch details"
// @Success 201 {object} services.PayoutBatchResult
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /payouts/batch [post]
func (h *PayoutHandler) CreatePayoutBatch(c *gin.Context) {
	var req CreatePayoutBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation Error",
			Message: err.Error(),
		})
		return
	}

	adminID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	adminUUID, err := uuid.Parse(adminID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Admin ID",
			Message: err.Error(),
		})
		return
	}

	result, err := h.payoutService.CreatePayoutBatch(req.Month, req.Year, adminUUID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to create payout batch",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// GetPayoutsByBatch handles retrieving payouts in a batch
// @Summary Get payouts by batch
// @Tags Payouts
// @Security BearerAuth
// @Param batch_id path string true "Batch ID"
// @Success 200 {array} models.Payout
// @Failure 400 {object} ErrorResponse
// @Router /payouts/batch/{batch_id} [get]
func (h *PayoutHandler) GetPayoutsByBatch(c *gin.Context) {
	batchID := c.Param("batch_id")
	batchUUID, err := uuid.Parse(batchID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Batch ID",
			Message: "Batch ID must be a valid UUID",
		})
		return
	}

	payouts, err := h.payoutService.GetPayoutsByBatch(batchUUID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to fetch payouts",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, payouts)
}

// GetStudentPayouts handles retrieving payouts for a student
// @Summary Get student payouts
// @Tags Payouts
// @Security BearerAuth
// @Param student_id path string true "Student ID"
// @Success 200 {array} models.Payout
// @Failure 400 {object} ErrorResponse
// @Router /payouts/student/{student_id} [get]
func (h *PayoutHandler) GetStudentPayouts(c *gin.Context) {
	studentID := c.Param("student_id")
	studentUUID, err := uuid.Parse(studentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Student ID",
			Message: "Student ID must be a valid UUID",
		})
		return
	}

	payouts, err := h.payoutService.GetPayoutsByStudent(studentUUID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to fetch payouts",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, payouts)
}

// GetMyPayouts handles retrieving current student's payouts
// @Summary Get my payouts
// @Tags Payouts
// @Security BearerAuth
// @Success 200 {array} models.Payout
// @Failure 401 {object} ErrorResponse
// @Router /payouts/me [get]
func (h *PayoutHandler) GetMyPayouts(c *gin.Context) {
	// This would need student ID from context
	// Implementation depends on how student ID is stored
	c.JSON(http.StatusOK, gin.H{"message": "Not implemented"})
}

// ApprovePayouts handles approving multiple payouts
// @Summary Approve payouts
// @Tags Payouts
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body ApprovePayoutRequest true "Payout IDs to approve"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Router /payouts/approve [post]
func (h *PayoutHandler) ApprovePayouts(c *gin.Context) {
	var req ApprovePayoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation Error",
			Message: err.Error(),
		})
		return
	}

	adminID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	adminUUID, err := uuid.Parse(adminID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Admin ID",
			Message: err.Error(),
		})
		return
	}

	for _, payoutID := range req.PayoutIDs {
		payoutUUID, err := uuid.Parse(payoutID)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "Invalid Payout ID",
				Message: payoutID + " is not a valid UUID",
			})
			return
		}

		if err := h.payoutService.ApprovePayout(payoutUUID, adminUUID); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "Approval Failed",
				Message: err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Payouts approved successfully",
	})
}

// RejectPayouts handles rejecting multiple payouts
// @Summary Reject payouts
// @Tags Payouts
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body RejectPayoutRequest true "Payout IDs to reject with reason"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Router /payouts/reject [post]
func (h *PayoutHandler) RejectPayouts(c *gin.Context) {
	var req RejectPayoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation Error",
			Message: err.Error(),
		})
		return
	}

	adminID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	adminUUID, err := uuid.Parse(adminID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Admin ID",
			Message: err.Error(),
		})
		return
	}

	for _, payoutID := range req.PayoutIDs {
		payoutUUID, err := uuid.Parse(payoutID)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "Invalid Payout ID",
				Message: payoutID + " is not a valid UUID",
			})
			return
		}

		if err := h.payoutService.RejectPayout(payoutUUID, adminUUID, req.Reason); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "Rejection Failed",
				Message: err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Payouts rejected successfully",
	})
}

// GetPayoutStatistics handles retrieving payout statistics
// @Summary Get payout statistics
// @Tags Payouts
// @Security BearerAuth
// @Param month query int true "Month (1-12)"
// @Param year query int true "Year"
// @Success 200 {object} map[string]interface{}
// @Router /payouts/statistics [get]
func (h *PayoutHandler) GetPayoutStatistics(c *gin.Context) {
	month, err := strconv.Atoi(c.Query("month"))
	if err != nil || month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Month",
			Message: "Month must be between 1 and 12",
		})
		return
	}

	year, err := strconv.Atoi(c.Query("year"))
	if err != nil || year < 2000 || year > 2100 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Year",
			Message: "Year must be valid",
		})
		return
	}

	stats, err := h.payoutService.GetPayoutStatistics(month, year)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to fetch statistics",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}
