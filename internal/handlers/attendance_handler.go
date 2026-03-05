package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"student-disbursement-system/internal/models"
	"student-disbursement-system/internal/services"
)

type AttendanceHandler struct {
	attendanceService *services.AttendanceService
	studentService    *services.StudentService
}

type MarkAttendanceRequest struct {
	StudentID    string     `json:"student_id" binding:"required"`
	Date         time.Time  `json:"date" binding:"required"`
	Status       string     `json:"status" binding:"required,oneof=present absent late excused"`
	CheckInTime  *time.Time `json:"check_in_time"`
	CheckOutTime *time.Time `json:"check_out_time"`
	Notes        string     `json:"notes"`
}

type BulkMarkAttendanceRequest struct {
	Attendances []MarkAttendanceRequest `json:"attendances" binding:"required,min=1,dive"`
}

func NewAttendanceHandler(attendanceService *services.AttendanceService, studentService *services.StudentService) *AttendanceHandler {
	return &AttendanceHandler{
		attendanceService: attendanceService,
		studentService:    studentService,
	}
}

// MarkAttendance handles marking attendance for a student
// @Summary Mark attendance
// @Tags Attendance
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body MarkAttendanceRequest true "Attendance details"
// @Success 201 {object} models.Attendance
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /attendance [post]
func (h *AttendanceHandler) MarkAttendance(c *gin.Context) {
	var req MarkAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation Error",
			Message: err.Error(),
		})
		return
	}

	// Get admin ID from context
	adminID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	studentUUID, err := uuid.Parse(req.StudentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Student ID",
			Message: "Student ID must be a valid UUID",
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

	input := services.MarkAttendanceInput{
		StudentID:    studentUUID,
		Date:         req.Date,
		Status:       models.AttendanceStatus(req.Status),
		CheckInTime:  req.CheckInTime,
		CheckOutTime: req.CheckOutTime,
		Notes:        req.Notes,
		MarkedBy:     adminUUID,
	}

	attendance, err := h.attendanceService.MarkAttendance(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to mark attendance",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, attendance)
}

// BulkMarkAttendance handles marking attendance for multiple students
// @Summary Bulk mark attendance
// @Tags Attendance
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body BulkMarkAttendanceRequest true "Bulk attendance details"
// @Success 201 {array} models.Attendance
// @Failure 400 {object} ErrorResponse
// @Router /attendance/bulk [post]
func (h *AttendanceHandler) BulkMarkAttendance(c *gin.Context) {
	var req BulkMarkAttendanceRequest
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

	var inputs []services.MarkAttendanceInput
	for _, att := range req.Attendances {
		studentUUID, err := uuid.Parse(att.StudentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "Invalid Student ID",
				Message: "One or more student IDs are invalid",
			})
			return
		}

		inputs = append(inputs, services.MarkAttendanceInput{
			StudentID:    studentUUID,
			Date:         att.Date,
			Status:       models.AttendanceStatus(att.Status),
			CheckInTime:  att.CheckInTime,
			CheckOutTime: att.CheckOutTime,
			Notes:        att.Notes,
			MarkedBy:     adminUUID,
		})
	}

	attendances, err := h.attendanceService.BulkMarkAttendance(inputs)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to mark attendance",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, attendances)
}

// GetAttendance handles retrieving attendance by ID
// @Summary Get attendance by ID
// @Tags Attendance
// @Security BearerAuth
// @Param id path string true "Attendance ID"
// @Success 200 {object} models.Attendance
// @Failure 404 {object} ErrorResponse
// @Router /attendance/{id} [get]
func (h *AttendanceHandler) GetAttendance(c *gin.Context) {
	id := c.Param("id")
	attendanceID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid ID",
			Message: "Attendance ID must be a valid UUID",
		})
		return
	}

	attendance, err := h.attendanceService.GetAttendanceByID(attendanceID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Not Found",
			Message: "Attendance record not found",
		})
		return
	}

	c.JSON(http.StatusOK, attendance)
}

// GetStudentAttendance handles retrieving attendance for a specific student
// @Summary Get student attendance
// @Tags Attendance
// @Security BearerAuth
// @Param student_id query string true "Student ID"
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {array} models.Attendance
// @Router /attendance/student [get]
func (h *AttendanceHandler) GetStudentAttendance(c *gin.Context) {
	studentID := c.Query("student_id")
	if studentID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Missing Parameter",
			Message: "student_id is required",
		})
		return
	}

	studentUUID, err := uuid.Parse(studentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid ID",
			Message: "Student ID must be a valid UUID",
		})
		return
	}

	startDate, err := time.Parse("2006-01-02", c.Query("start_date"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Date",
			Message: "start_date must be in YYYY-MM-DD format",
		})
		return
	}

	endDate, err := time.Parse("2006-01-02", c.Query("end_date"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid Date",
			Message: "end_date must be in YYYY-MM-DD format",
		})
		return
	}

	attendances, err := h.attendanceService.GetStudentAttendance(studentUUID, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to fetch attendance",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, attendances)
}

// GetAttendanceSummary handles retrieving attendance summary for a month
// @Summary Get attendance summary
// @Tags Attendance
// @Security BearerAuth
// @Param month query int true "Month (1-12)"
// @Param year query int true "Year"
// @Success 200 {object} map[string]interface{}
// @Router /attendance/summary [get]
func (h *AttendanceHandler) GetAttendanceSummary(c *gin.Context) {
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

	summary, err := h.attendanceService.GetAttendanceSummary(month, year)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to fetch summary",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, summary)
}

// GetLowAttendance handles retrieving students with low attendance
// @Summary Get students with low attendance
// @Tags Attendance
// @Security BearerAuth
// @Param month query int true "Month (1-12)"
// @Param year query int true "Year"
// @Param threshold query float64 false "Attendance threshold" default(80)
// @Success 200 {array} map[string]interface{}
// @Router /attendance/low-attendance [get]
func (h *AttendanceHandler) GetLowAttendance(c *gin.Context) {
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

	threshold, _ := strconv.ParseFloat(c.DefaultQuery("threshold", "80"), 64)

	students, err := h.attendanceService.GetStudentsWithLowAttendance(month, year, threshold)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to fetch data",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, students)
}
