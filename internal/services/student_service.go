package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"student-disbursement-system/internal/models"
)

type StudentService struct {
	db *gorm.DB
}

func NewStudentService(db *gorm.DB) *StudentService {
	return &StudentService{db: db}
}

type CreateStudentInput struct {
	UserID           uuid.UUID
	StudentID        string
	DateOfBirth      time.Time
	Address          string
	City             string
	State            string
	Country          string
	PostalCode       string
	EmergencyContact string
	EmergencyPhone   string
	Program          string
	Department       string
	Level            int
	EnrollmentDate   time.Time
	MonthlyAmount    float64
	BankAccountName  string
	BankAccountNo    string
	BankName         string
	BankCode         string
}

func (s *StudentService) CreateStudent(input CreateStudentInput) (*models.Student, error) {
	// Check if student already exists
	var existingStudent models.Student
	result := s.db.Where("student_id = ? OR user_id = ?", input.StudentID, input.UserID).First(&existingStudent)
	if result.Error == nil {
		return nil, errors.New("student with this ID or user already exists")
	} else if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}

	student := &models.Student{
		UserID:           input.UserID,
		StudentID:        input.StudentID,
		DateOfBirth:      input.DateOfBirth,
		Address:          input.Address,
		City:             input.City,
		State:            input.State,
		Country:          input.Country,
		PostalCode:       input.PostalCode,
		EmergencyContact: input.EmergencyContact,
		EmergencyPhone:   input.EmergencyPhone,
		Program:          input.Program,
		Department:       input.Department,
		Level:            input.Level,
		EnrollmentDate:   input.EnrollmentDate,
		Status:           models.StatusActive,
		MonthlyAmount:    input.MonthlyAmount,
		BankAccountName:  input.BankAccountName,
		BankAccountNo:    input.BankAccountNo,
		BankName:         input.BankName,
		BankCode:         input.BankCode,
	}

	if err := s.db.Create(student).Error; err != nil {
		return nil, err
	}

	return student, nil
}

func (s *StudentService) GetStudentByID(id uuid.UUID) (*models.Student, error) {
	var student models.Student
	err := s.db.Preload("User").First(&student, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &student, nil
}

func (s *StudentService) GetStudentByUserID(userID uuid.UUID) (*models.Student, error) {
	var student models.Student
	err := s.db.Preload("User").First(&student, "user_id = ?", userID).Error
	if err != nil {
		return nil, err
	}
	return &student, nil
}

func (s *StudentService) GetStudentByStudentID(studentID string) (*models.Student, error) {
	var student models.Student
	err := s.db.Preload("User").First(&student, "student_id = ?", studentID).Error
	if err != nil {
		return nil, err
	}
	return &student, nil
}

func (s *StudentService) GetAllStudents(page, pageSize int, status *models.StudentStatus) ([]models.Student, int64, error) {
	var students []models.Student
	var total int64

	query := s.db.Model(&models.Student{}).Preload("User")

	if status != nil {
		query = query.Where("status = ?", *status)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Pagination
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at desc").Find(&students).Error; err != nil {
		return nil, 0, err
	}

	return students, total, nil
}

func (s *StudentService) UpdateStudent(id uuid.UUID, updates map[string]interface{}) (*models.Student, error) {
	var student models.Student
	if err := s.db.First(&student, "id = ?", id).Error; err != nil {
		return nil, err
	}

	if err := s.db.Model(&student).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &student, nil
}

func (s *StudentService) UpdateBankDetails(id uuid.UUID, accountName, accountNo, bankName, bankCode string) error {
	updates := map[string]interface{}{
		"bank_account_name": accountName,
		"bank_account_no":   accountNo,
		"bank_name":         bankName,
		"bank_code":         bankCode,
	}
	return s.db.Model(&models.Student{}).Where("id = ?", id).Updates(updates).Error
}

func (s *StudentService) DeactivateStudent(id uuid.UUID) error {
	return s.db.Model(&models.Student{}).Where("id = ?", id).Update("status", models.StatusInactive).Error
}

func (s *StudentService) GetStudentsByStatus(status models.StudentStatus) ([]models.Student, error) {
	var students []models.Student
	err := s.db.Preload("User").Where("status = ?", status).Find(&students).Error
	return students, err
}

func (s *StudentService) GetStudentsForPayout(month, year int) ([]models.Student, error) {
	// Get students with required attendance for the given month
	var students []models.Student

	subQuery := s.db.Table("attendances").
		Select("student_id, COUNT(*) as total_days, SUM(CASE WHEN status IN ('present', 'late') THEN 1 ELSE 0 END) as present_days").
		Where("EXTRACT(MONTH FROM date) = ? AND EXTRACT(YEAR FROM date) = ?", month, year).
		Group("student_id")

	err := s.db.Table("students").
		Select("students.*").
		Joins("JOIN (?) as att ON students.id = att.student_id", subQuery).
		Where("students.status = ?", models.StatusActive).
		Where("(att.present_days::float / att.total_days::float) * 100 >= ?", 80.0).
		Find(&students).Error

	return students, err
}

func (s *StudentService) GetStudentAttendanceSummary(studentID uuid.UUID, month, year int) (map[string]interface{}, error) {
	var result struct {
		TotalDays   int
		PresentDays int
		LateDays    int
		AbsentDays  int
		ExcusedDays int
		Percentage  float64
	}

	query := `
        SELECT 
            COUNT(*) as total_days,
            SUM(CASE WHEN status = 'present' THEN 1 ELSE 0 END) as present_days,
            SUM(CASE WHEN status = 'late' THEN 1 ELSE 0 END) as late_days,
            SUM(CASE WHEN status = 'absent' THEN 1 ELSE 0 END) as absent_days,
            SUM(CASE WHEN status = 'excused' THEN 1 ELSE 0 END) as excused_days,
            (SUM(CASE WHEN status IN ('present', 'late') THEN 1 ELSE 0 END)::float / COUNT(*)::float) * 100 as percentage
        FROM attendances
        WHERE student_id = $1 
        AND EXTRACT(MONTH FROM date) = $2 
        AND EXTRACT(YEAR FROM date) = $3
    `

	if err := s.db.Raw(query, studentID, month, year).Scan(&result).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_days":   result.TotalDays,
		"present_days": result.PresentDays,
		"late_days":    result.LateDays,
		"absent_days":  result.AbsentDays,
		"excused_days": result.ExcusedDays,
		"percentage":   result.Percentage,
		"is_eligible":  result.Percentage >= 80.0,
	}, nil
}
