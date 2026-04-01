package api

import (
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/test-forge/test-forge/internal/middleware"
	"github.com/test-forge/test-forge/internal/models"
	"github.com/test-forge/test-forge/internal/services"
	"gorm.io/gorm"
)

type SubmissionHandler struct {
	db      *gorm.DB
	storage *services.StorageService
	worker  *services.BuildWorker
}

func NewSubmissionHandler(db *gorm.DB, storage *services.StorageService, worker *services.BuildWorker) *SubmissionHandler {
	return &SubmissionHandler{db: db, storage: storage, worker: worker}
}

// Submit handles file upload submission for an assignment.
func (h *SubmissionHandler) Submit(c *gin.Context) {
	assignmentID := c.Param("id")

	// Validate assignment exists and is active
	var assignment models.Assignment
	if err := h.db.First(&assignment, "id = ?", assignmentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "assignment not found"})
		return
	}

	if !assignment.Active {
		c.JSON(http.StatusBadRequest, gin.H{"error": "assignment is not active"})
		return
	}

	// Handle file upload
	file, err := c.FormFile("submission")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "submission zip file is required"})
		return
	}

	userID := middleware.GetUserID(c)
	submissionID := uuid.New()

	// Save uploaded zip to temp
	tmpFile := filepath.Join(os.TempDir(), submissionID.String()+".zip")
	if err := c.SaveUploadedFile(file, tmpFile); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save uploaded file"})
		return
	}
	defer os.Remove(tmpFile)

	// Extract submission
	submissionDir, err := h.storage.SaveUpload(submissionID.String(), tmpFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create or find a project group for this user+assignment
	var group models.ProjectGroup
	err = h.db.Joins("JOIN group_members ON group_members.group_id = project_groups.id").
		Where("project_groups.assignment_id = ? AND group_members.user_id = ?", assignmentID, userID).
		First(&group).Error

	if err != nil {
		// Create a new group
		group = models.ProjectGroup{
			ID:           uuid.New(),
			AssignmentID: assignment.ID,
		}
		h.db.Create(&group)
		h.db.Create(&models.GroupMember{
			GroupID: group.ID,
			UserID:  userID,
		})
	}

	// Create submission
	submission := models.Submission{
		ID:            submissionID,
		AssignmentID:  assignment.ID,
		GroupID:       group.ID,
		Status:        models.StatusSubmitted,
		SubmissionDir: submissionDir,
		SubmittedAt:   time.Now(),
	}

	if err := h.db.Create(&submission).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create submission"})
		return
	}

	// Enqueue for building
	h.worker.Enqueue(submissionID)

	c.JSON(http.StatusCreated, submission)
}

// List returns submissions for the current user (or all if teacher).
func (h *SubmissionHandler) List(c *gin.Context) {
	role := middleware.GetUserRole(c)
	userID := middleware.GetUserID(c)

	var submissions []models.Submission

	if role == models.RoleTeacher || role == models.RoleAdmin {
		// Teachers can see all submissions, optionally filtered by assignment
		assignmentID := c.Query("assignment_id")
		query := h.db.Preload("Assignment").Preload("Group.Members.User").Order("submitted_at DESC")
		if assignmentID != "" {
			query = query.Where("assignment_id = ?", assignmentID)
		}
		if err := query.Find(&submissions).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list submissions"})
			return
		}
	} else {
		// Students see only their own submissions
		if err := h.db.
			Preload("Assignment").
			Preload("Group.Members.User").
			Joins("JOIN project_groups ON project_groups.id = submissions.group_id").
			Joins("JOIN group_members ON group_members.group_id = project_groups.id").
			Where("group_members.user_id = ?", userID).
			Order("submitted_at DESC").
			Find(&submissions).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list submissions"})
			return
		}
	}

	c.JSON(http.StatusOK, submissions)
}

// Get returns a single submission with its status.
func (h *SubmissionHandler) Get(c *gin.Context) {
	id := c.Param("id")

	var submission models.Submission
	if err := h.db.
		Preload("Assignment").
		Preload("Group.Members.User").
		First(&submission, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "submission not found"})
		return
	}

	c.JSON(http.StatusOK, submission)
}
