package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/test-forge/test-forge/internal/middleware"
	"github.com/test-forge/test-forge/internal/models"
	"gorm.io/gorm"
)

type ReportHandler struct {
	db *gorm.DB
}

func NewReportHandler(db *gorm.DB) *ReportHandler {
	return &ReportHandler{db: db}
}

// FullBuildReport is the combined report returned by the API.
type FullBuildReport struct {
	Submission models.Submission         `json:"submission"`
	Reports    []models.SubmissionReport `json:"reports"`
	Tests      []models.TestReport       `json:"tests"`
	BuildLog   *models.BuildLog          `json:"build_log,omitempty"`
}

// GetBuildReport returns the full build report for a submission.
func (h *ReportHandler) GetBuildReport(c *gin.Context) {
	id := c.Param("id")

	var submission models.Submission
	if err := h.db.
		Preload("Assignment").
		Preload("Group.Members.User").
		First(&submission, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "submission not found"})
		return
	}

	// Authorization: students can only see their own reports
	role := middleware.GetUserRole(c)
	if role == models.RoleStudent {
		userID := middleware.GetUserID(c)
		var count int64
		h.db.Model(&models.GroupMember{}).
			Where("group_id = ? AND user_id = ?", submission.GroupID, userID).
			Count(&count)
		if count == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to view this report"})
			return
		}
	}

	var reports []models.SubmissionReport
	h.db.Where("submission_id = ?", id).Find(&reports)

	var tests []models.TestReport
	h.db.Where("submission_id = ?", id).Find(&tests)

	var buildLog models.BuildLog
	h.db.Where("submission_id = ?", id).First(&buildLog)

	report := FullBuildReport{
		Submission: submission,
		Reports:    reports,
		Tests:      tests,
	}

	if buildLog.ID != [16]byte{} {
		report.BuildLog = &buildLog
	}

	c.JSON(http.StatusOK, report)
}

// AssignmentReportEntry represents one submission summary in the assignment report.
type AssignmentReportEntry struct {
	SubmissionID string `json:"submission_id"`
	GroupMembers []struct {
		Username string `json:"username"`
	} `json:"group_members"`
	Status      string `json:"status"`
	PassedTests int    `json:"passed_tests"`
	TotalTests  int    `json:"total_tests"`
	SubmittedAt string `json:"submitted_at"`
}

// GetAssignmentReport returns a summary of all submissions for an assignment.
func (h *ReportHandler) GetAssignmentReport(c *gin.Context) {
	assignmentID := c.Param("id")

	var assignment models.Assignment
	if err := h.db.First(&assignment, "id = ?", assignmentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "assignment not found"})
		return
	}

	// Only teacher/admin can view assignment reports
	role := middleware.GetUserRole(c)
	if role == models.RoleStudent {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		return
	}

	var submissions []models.Submission
	h.db.
		Preload("Group.Members.User").
		Where("assignment_id = ?", assignmentID).
		Order("submitted_at DESC").
		Find(&submissions)

	type SubmissionSummary struct {
		Submission models.Submission         `json:"submission"`
		Reports    []models.SubmissionReport `json:"reports"`
	}

	var summaries []SubmissionSummary
	for _, sub := range submissions {
		var reports []models.SubmissionReport
		h.db.Where("submission_id = ?", sub.ID).Find(&reports)
		summaries = append(summaries, SubmissionSummary{
			Submission: sub,
			Reports:    reports,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"assignment":  assignment,
		"submissions": summaries,
	})
}
