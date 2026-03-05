package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"student-disbursement-system/internal/models"
)

type AttendanceService struct {
	db *gorm.DB
}

func NewAttendanceService(db *gorm.DB) *AttendanceService {
	return &AttendanceService{db: db}
}

type MarkAttendanceInput struct {
	StudentID    uuid.UUID
	Date         time.Time
	Status       models.AttendanceStatus
	CheckInTime  *time.Time
	CheckOutTime *time.Time
	Notes        string
	MarkedBy     uuid.UUID
}

func (s *AttendanceService) MarkAttendance(input MarkAttendanceInput) (*models.Attendance, error) {
	// Check if attendance already marked for this student on this date
	var existingAttendance models.Attendance
	err := s.db.Where("student_id = ? AND date = ?", input.StudentID, input.Date.Format("2006-01-02")).First(&existingAttendance).Error

	if err == nil {
		// Update existing
		existingAttendance.Status = input.Status
		existingAttendance.CheckInTime = input.CheckInTime
		existingAttendance.CheckOutTime = input.CheckOutTime
		existingAttendance.Notes = input.Notes
		existingAttendance.MarkedBy = input.MarkedBy

		if err := s.db.Save(&existingAttendance).Error; err != nil {
			return nil, err
		}
		return &existingAttendance, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Create new
	attendance := &models.Attendance{
		StudentID:    input.StudentID,
		Date:         input.Date,
		Status:       input.Status,
		CheckInTime:  input.CheckInTime,
		CheckOutTime: input.CheckOutTime,
		Notes:        input.Notes,
		MarkedBy:     input.MarkedBy,
	}

	if err := s.db.Create(attendance).Error; err != nil {
		return nil, err
	}

	return attendance, nil
}

func (s *AttendanceService) GetAttendanceByID(id uuid.UUID) (*models.Attendance, error) {
	var attendance models.Attendance
	err := s.db.Preload("Student").Preload("Student.User").First(&attendance, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &attendance, nil
}

func (s *AttendanceService) GetStudentAttendance(studentID uuid.UUID, startDate, endDate time.Time) ([]models.Attendance, error) {
	var attendances []models.Attendance
	err := s.db.Where("student_id = ? AND date BETWEEN ? AND ?", studentID, startDate, endDate).
		Order("date desc").
		Find(&attendances).Error
	return attendances, err
}

func (s *AttendanceService) GetMonthlyAttendance(studentID uuid.UUID, month, year int) ([]models.Attendance, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	return s.GetStudentAttendance(studentID, startDate, endDate)
}

func (s *AttendanceService) GetAttendanceSummary(month, year int) (map[string]interface{}, error) {
	var result struct {
		TotalStudents int
		PresentCount  int
		AbsentCount   int
		LateCount     int
		ExcusedCount  int
		AverageRate   float64
	}

	query := `
        WITH monthly_stats AS (
            SELECT 
                student_id,
                COUNT(*) as total_days,
                SUM(CASE WHEN status IN ('present', 'late') THEN 1 ELSE 0 END) as present_days
            FROM attendances
            WHERE EXTRACT(MONTH FROM date) = $1 AND EXTRACT(YEAR FROM date) = $2
            GROUP BY student_id
        )
        SELECT 
            COUNT(DISTINCT student_id) as total_students,
            SUM(CASE WHEN status = 'present' THEN 1 ELSE 0 END) as present_count,
            SUM(CASE WHEN status = 'absent' THEN 1 ELSE 0 END) as absent_count,
            SUM(CASE WHEN status = 'late' THEN 1 ELSE 0 END) as late_count,
            SUM(CASE WHEN status = 'excused' THEN 1 ELSE 0 END) as excused_count,
            COALESCE(AVG((present_days::float / total_days::float) * 100), 0) as average_rate
        FROM attendances a
        LEFT JOIN monthly_stats ms ON a.student_id = ms.student_id
        WHERE EXTRACT(MONTH FROM a.date) = $1 AND EXTRACT(YEAR FROM a.date) = $2
    `

	if err := s.db.Raw(query, month, year).Scan(&result).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_students": result.TotalStudents,
		"present_count":  result.PresentCount,
		"absent_count":   result.AbsentCount,
		"late_count":     result.LateCount,
		"excused_count":  result.ExcusedCount,
		"average_rate":   result.AverageRate,
	}, nil
}

func (s *AttendanceService) BulkMarkAttendance(inputs []MarkAttendanceInput) ([]models.Attendance, error) {
	var attendances []models.Attendance
	var errors []error

	for _, input := range inputs {
		attendance, err := s.MarkAttendance(input)
		if err != nil {
			errors = append(errors, err)
			continue
		}
		attendances = append(attendances, *attendance)
	}

	if len(errors) > 0 {
		return attendances, errors[0] // Return first error
	}

	return attendances, nil
}

func (s *AttendanceService) GetStudentsWithLowAttendance(month, year int, threshold float64) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	query := `
        SELECT 
            s.id,
            s.student_id,
            u.first_name,
            u.last_name,
            u.email,
            COUNT(a.*) as total_days,
            SUM(CASE WHEN a.status IN ('present', 'late') THEN 1 ELSE 0 END) as present_days,
            (SUM(CASE WHEN a.status IN ('present', 'late') THEN 1 ELSE 0 END)::float / COUNT(a.*)::float) * 100 as attendance_rate
        FROM students s
        JOIN users u ON s.user_id = u.id
        LEFT JOIN attendances a ON s.id = a.student_id 
            AND EXTRACT(MONTH FROM a.date) = $1 
            AND EXTRACT(YEAR FROM a.date) = $2
        WHERE s.status = 'active'
        GROUP BY s.id, u.first_name, u.last_name, u.email
        HAVING (SUM(CASE WHEN a.status IN ('present', 'late') THEN 1 ELSE 0 END)::float / COUNT(a.*)::float) * 100 < $3
    `

	rows, err := s.db.Raw(query, month, year, threshold).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var result map[string]interface{}
		if err := s.db.ScanRows(rows, &result); err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	return results, nil
}
