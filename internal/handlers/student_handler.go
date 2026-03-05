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

type StudentHandler struct {
	studentService    *services.StudentService
	attendanceService *services.AttendanceService
}

type CreateStudentRequest struct {
	StudentID        string    `json:"student_id" binding:"required"`
	DateOfBirth      time.Time `json:"date_of_birth" binding:"required"`
	Address          string    `json:"address" binding:"required"`
	City             string    `json:"city" binding:"required"`
	State            string    `json:"state" binding:"required"`
	Country          string    `json:"country" binding:"required"`
	PostalCode       string    `json:"postal_code"`
	EmergencyContact string    `json:"emergency_contact" binding:"required"`
	EmergencyPhone   string    `json:"emergency_phone" binding:"required"`
	Program          string    `json:"program" binding:"required"`
	Department       string    `json:"department" binding:"required"`
	Level            int       `json:"level" binding:"required,min=1"`
	EnrollmentDate   time.Time `json:"enrollment_date" binding:"required"`
	MonthlyAmount    float64   `json:"monthly_amount" binding:"required,min=0"`
	BankAccountName  string    `json:"bank_account_name" binding:"required"`
	BankAccountNo    string    `json:"bank_account_no" binding:"required"`
	BankName         string    `json:"bank_name" binding:"required"`
	BankCode         string    `json:"bank_code" binding:"required"`
}

type UpdateStudentRequest struct {
	Address          string  `json:"address"`
	City             string  `json:"city"`
	State            string  `json:"state"`
	Country          string  `json:"country"`
	PostalCode       string  `json:"postal_code"`
	EmergencyContact string  `json:"emergency_contact"`
	EmergencyPhone   string  `json:"emergency_phone"`
	Program          string  `json:"program"`
	Department       string  `json:"department"`
	Level            int     `json:"level"`
	MonthlyAmount    float64 `json:"monthly_amount"`
	Status           string  `json:"status"`
}

type UpdateBankDetailsRequest struct {
	BankAccountName string `json:"bank_account_name" binding:"required"`
	BankAccountNo   string `json:"bank_account_no" binding:"required"`
	BankName        string `json:"bank_name" binding:"required"`
	BankCode        string `json:"bank_code" binding:"required"`
}

func NewStudentHandler(studentService *services.StudentService, attendanceService *services.AttendanceService) *StudentHandler {
	return &StudentHandler{
		studentService:    studentService,
		attendanceService: attendanceService,
	}
}

// CreateStudent handles student creation
// @Summary Create a new student profile
// @Tags Students
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateStudentRequest true "Student details"
// @Success 201 {object} models.Student
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /students [post]
func (h *StudentHandler) CreateStudent(c *gin.Context) {
	var req CreateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation Error",
			Message: err.Error(),
		})
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid User ID",
			Message: err.Error(),
		})
		return
	}

	input := services.CreateStudentInput{
		UserID:           userUUID,
		StudentID:        req.StudentID,
		DateOfBirth:      req.DateOfBirth,
		Address:          req.Address,
		City:             req.City,
		State:            req.State,
		Country:          req.Country,
		PostalCode:       req.PostalCode,
		EmergencyContact: req.EmergencyContact,
		EmergencyPhone:   req.EmergencyPhone,
		Program:          req.Program,
		Department:       req.Department,
		Level:            req.Level,
		EnrollmentDate:   req.EnrollmentDate,
		MonthlyAmount:    req.MonthlyAmount,
		BankAccountName:  req.BankAccountName,
		BankAccountNo:    req.BankAccountNo,
		BankName:         req.BankName,
		BankCode:         req.BankCode,
	}

	student, err := h.studentService.CreateStudent(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Creation Failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, student)
}

// GetStudent handles retrieving a student by ID
// @Summary Get student by ID
// @Tags Students
// @Security BearerAuth
// @Param id path string true "Student ID"
// @Success 200 {object} models.Student
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /students/{id} [get]
func (h *StudentHandler) GetStudent(c *gin.Context) {
	id := c.Param("id")
	studentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid ID",
			Message: "Student ID must be a valid UUID",
		})
		return
	}

	student, err := h.studentService.GetStudentByID(studentID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Not Found",
			Message: "Student not found",
		})
		return
	}

	c.JSON(http.StatusOK, student)
}

// GetMyProfile handles retrieving the current user's student profile
// @Summary Get current student profile
// @Tags Students
// @Security BearerAuth
// @Success 200 {object} models.Student
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /students/me [get]
func (h *StudentHandler) GetMyProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid User ID",
			Message: err.Error(),
		})
		return
	}

	student, err := h.studentService.GetStudentByUserID(userUUID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Not Found",
			Message: "Student profile not found",
		})
		return
	}

	c.JSON(http.StatusOK, student)
}

// GetAllStudents handles retrieving all students with pagination
// @Summary Get all students
// @Tags Students
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param status query string false "Filter by status" Enums(active,inactive,graduated,suspended)
// @Success 200 {object} PaginatedResponse
// @Failure 500 {object} ErrorResponse
// @Router /students [get]
func (h *StudentHandler) GetAllStudents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	var status *models.StudentStatus
	if statusStr := c.Query("status"); statusStr != "" {
		s := models.StudentStatus(statusStr)
		status = &s
	}

	students, total, err := h.studentService.GetAllStudents(page, pageSize, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Server Error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, PaginatedResponse{
		Data:       students,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// UpdateStudent handles updating a student
// @Summary Update student
// @Tags Students
// @Security BearerAuth
// @Param id path string true "Student ID"
// @Param request body UpdateStudentRequest true "Update details"
// @Success 200 {object} models.Student
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /students/{id} [put]
func (h *StudentHandler) UpdateStudent(c *gin.Context) {
	id := c.Param("id")
	studentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid ID",
			Message: "Student ID must be a valid UUID",
		})
		return
	}

	var req UpdateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation Error",
			Message: err.Error(),
		})
		return
	}

	updates := make(map[string]interface{})
	if req.Address != "" {
		updates["address"] = req.Address
	}
	if req.City != "" {
		updates["city"] = req.City
	}
	if req.State != "" {
		updates["state"] = req.State
	}
	if req.Country != "" {
		updates["country"] = req.Country
	}
	if req.PostalCode != "" {
		updates["postal_code"] = req.PostalCode
	}
	if req.EmergencyContact != "" {
		updates["emergency_contact"] = req.EmergencyContact
	}
	if req.EmergencyPhone != "" {
		updates["emergency_phone"] = req.EmergencyPhone
	}
	if req.Program != "" {
		updates["program"] = req.Program
	}
	if req.Department != "" {
		updates["department"] = req.Department
	}
	if req.Level > 0 {
		updates["level"] = req.Level
	}
	if req.MonthlyAmount > 0 {
		updates["monthly_amount"] = req.MonthlyAmount
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	student, err := h.studentService.UpdateStudent(studentID, updates)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Update Failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, student)
}

// UpdateBankDetails handles updating student bank details
// @Summary Update bank details
// @Tags Students
// @Security BearerAuth
// @Param id path string true "Student ID"
// @Param request body UpdateBankDetailsRequest true "Bank details"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /students/{id}/bank-details [put]
func (h *StudentHandler) UpdateBankDetails(c *gin.Context) {
	id := c.Param("id")
	studentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid ID",
			Message: "Student ID must be a valid UUID",
		})
		return
	}

	var req UpdateBankDetailsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Validation Error",
			Message: err.Error(),
		})
		return
	}

	err = h.studentService.UpdateBankDetails(
		studentID,
		req.BankAccountName,
		req.BankAccountNo,
		req.BankName,
		req.BankCode,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Update Failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, SuccessResponse{
		Message: "Bank details updated successfully",
	})
}

// GetStudentAttendance handles retrieving student attendance
// @Summary Get student attendance
// @Tags Students
// @Security BearerAuth
// @Param id path string true "Student ID"
// @Param month query int true "Month (1-12)"
// @Param year query int true "Year"
// @Success 200 {array} models.Attendance
// @Failure 400 {object} ErrorResponse
// @Router /students/{id}/attendance [get]
func (h *StudentHandler) GetStudentAttendance(c *gin.Context) {
	id := c.Param("id")
	studentID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid ID",
			Message: "Student ID must be a valid UUID",
		})
		return
	}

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

	attendances, err := h.attendanceService.GetMonthlyAttendance(studentID, month, year)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to fetch attendance",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, attendances)
}

// GetMyAttendance handles retrieving current student's attendance
// @Summary Get my attendance
// @Tags Students
// @Security BearerAuth
// @Param month query int true "Month (1-12)"
// @Param year query int true "Year"
// @Success 200 {array} models.Attendance
// @Failure 401 {object} ErrorResponse
// @Router /students/me/attendance [get]
func (h *StudentHandler) GetMyAttendance(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "Unauthorized",
			Message: "User not authenticated",
		})
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid User ID",
			Message: err.Error(),
		})
		return
	}

	student, err := h.studentService.GetStudentByUserID(userUUID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "Not Found",
			Message: "Student profile not found",
		})
		return
	}

	month, _ := strconv.Atoi(c.DefaultQuery("month", strconv.Itoa(int(time.Now().Month()))))
	year, _ := strconv.Atoi(c.DefaultQuery("year", strconv.Itoa(time.Now().Year())))

	attendances, err := h.attendanceService.GetMonthlyAttendance(student.ID, month, year)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Failed to fetch attendance",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, attendances)
}
