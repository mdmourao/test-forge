package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Language represents a supported programming language.
type Language string

const (
	LangJava   Language = "java"
	LangGolang Language = "golang"
	LangPython Language = "python"
)

// Role represents a user role.
type Role string

const (
	RoleStudent Role = "student"
	RoleTeacher Role = "teacher"
	RoleAdmin   Role = "admin"
)

// SubmissionStatus represents the state of a submission.
type SubmissionStatus string

const (
	StatusSubmitted SubmissionStatus = "submitted"
	StatusBuilding  SubmissionStatus = "building"
	StatusValidated SubmissionStatus = "validated"
	StatusFailed    SubmissionStatus = "failed"
	StatusTimeout   SubmissionStatus = "timeout"
	StatusError     SubmissionStatus = "error"
)

// ReportIndicator represents the type of check in a submission report.
type ReportIndicator string

const (
	IndicatorStructure   ReportIndicator = "structure"
	IndicatorCompilation ReportIndicator = "compilation"
	IndicatorTests       ReportIndicator = "tests"
)

// ReportStatus is OK or NOK.
type ReportStatus string

const (
	ReportOK  ReportStatus = "ok"
	ReportNOK ReportStatus = "nok"
)

// --- Entities ---

// User represents a registered user (student, teacher, or admin).
type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Username     string    `gorm:"uniqueIndex;size:100;not null" json:"username"`
	Email        string    `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Role         Role      `gorm:"size:20;not null;default:'student'" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

// Assignment represents a programming assignment created by a teacher.
type Assignment struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Name            string     `gorm:"size:255;not null" json:"name"`
	Description     string     `gorm:"type:text" json:"description"`
	Language        Language   `gorm:"size:20;not null" json:"language"`
	TeacherID       uuid.UUID  `gorm:"type:uuid;not null" json:"teacher_id"`
	Teacher         User       `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	TeacherFilesDir string     `gorm:"size:500" json:"-"`
	DueDate         *time.Time `json:"due_date,omitempty"`
	MaxMemoryMB     int        `gorm:"default:512" json:"max_memory_mb"`
	TimeoutSeconds  int        `gorm:"default:180" json:"timeout_seconds"`
	Active          bool       `gorm:"default:true" json:"active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (a *Assignment) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

// Submission represents a student code submission.
type Submission struct {
	ID              uuid.UUID        `gorm:"type:uuid;primaryKey" json:"id"`
	AssignmentID    uuid.UUID        `gorm:"type:uuid;not null;index" json:"assignment_id"`
	Assignment      Assignment       `gorm:"foreignKey:AssignmentID" json:"assignment,omitempty"`
	GroupID         uuid.UUID        `gorm:"type:uuid;not null;index" json:"group_id"`
	Group           ProjectGroup     `gorm:"foreignKey:GroupID" json:"group,omitempty"`
	Status          SubmissionStatus `gorm:"size:20;not null;default:'submitted'" json:"status"`
	StatusMessage   string           `gorm:"type:text" json:"status_message,omitempty"`
	SubmissionDir   string           `gorm:"size:500" json:"-"`
	SubmittedAt     time.Time        `json:"submitted_at"`
	BuildStartedAt  *time.Time       `json:"build_started_at,omitempty"`
	BuildFinishedAt *time.Time       `json:"build_finished_at,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

func (s *Submission) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

// ProjectGroup represents a group of students who submitted together.
type ProjectGroup struct {
	ID           uuid.UUID     `gorm:"type:uuid;primaryKey" json:"id"`
	AssignmentID uuid.UUID     `gorm:"type:uuid;not null;index" json:"assignment_id"`
	Members      []GroupMember `gorm:"foreignKey:GroupID" json:"members,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
}

func (g *ProjectGroup) BeforeCreate(tx *gorm.DB) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	return nil
}

// GroupMember links a user to a project group.
type GroupMember struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	GroupID uuid.UUID `gorm:"type:uuid;not null;index" json:"group_id"`
	UserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	User    User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (m *GroupMember) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

// SubmissionReport stores per-indicator results for a submission.
type SubmissionReport struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	SubmissionID uuid.UUID       `gorm:"type:uuid;not null;index" json:"submission_id"`
	Indicator    ReportIndicator `gorm:"size:30;not null" json:"indicator"`
	Status       ReportStatus    `gorm:"size:10;not null" json:"status"`
	Progress     int             `gorm:"default:0" json:"progress"`
	Goal         int             `gorm:"default:0" json:"goal"`
	Message      string          `gorm:"type:text" json:"message,omitempty"`
}

func (r *SubmissionReport) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

// TestReport stores individual test case results.
type TestReport struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	SubmissionID uuid.UUID `gorm:"type:uuid;not null;index" json:"submission_id"`
	TestName     string    `gorm:"size:500;not null" json:"test_name"`
	ClassName    string    `gorm:"size:500" json:"class_name,omitempty"`
	Passed       bool      `gorm:"not null" json:"passed"`
	ErrorMessage string    `gorm:"type:text" json:"error_message,omitempty"`
	DurationMs   int64     `gorm:"default:0" json:"duration_ms"`
}

func (t *TestReport) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

// BuildLog stores the raw build output for a submission.
type BuildLog struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	SubmissionID uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"submission_id"`
	RawOutput    string    `gorm:"type:text" json:"raw_output"`
}

func (b *BuildLog) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}
