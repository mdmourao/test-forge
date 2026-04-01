package api

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/test-forge/test-forge/internal/middleware"
	"github.com/test-forge/test-forge/internal/models"
	"github.com/test-forge/test-forge/internal/runner"
	"github.com/test-forge/test-forge/internal/services"
	"gorm.io/gorm"
)

type AssignmentHandler struct {
	db            *gorm.DB
	storage       *services.StorageService
	runnerManager *runner.Manager
}

func NewAssignmentHandler(db *gorm.DB, storage *services.StorageService, rm *runner.Manager) *AssignmentHandler {
	return &AssignmentHandler{db: db, storage: storage, runnerManager: rm}
}

type CreateAssignmentRequest struct {
	Name           string `form:"name" binding:"required"`
	Description    string `form:"description"`
	Language       string `form:"language" binding:"required,oneof=java golang python"`
	DueDate        string `form:"due_date"`
	MaxMemoryMB    int    `form:"max_memory_mb"`
	TimeoutSeconds int    `form:"timeout_seconds"`
}

// List returns all assignments.
func (h *AssignmentHandler) List(c *gin.Context) {
	var assignments []models.Assignment

	role := middleware.GetUserRole(c)
	userID := middleware.GetUserID(c)

	query := h.db.Preload("Teacher").Order("created_at DESC")

	// Teachers see only their assignments; students see active ones
	if role == models.RoleTeacher {
		query = query.Where("teacher_id = ?", userID)
	} else if role == models.RoleStudent {
		query = query.Where("active = ?", true)
	}

	if err := query.Find(&assignments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list assignments"})
		return
	}

	c.JSON(http.StatusOK, assignments)
}

// Get returns a single assignment by ID.
func (h *AssignmentHandler) Get(c *gin.Context) {
	id := c.Param("id")

	var assignment models.Assignment
	if err := h.db.Preload("Teacher").First(&assignment, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "assignment not found"})
		return
	}

	c.JSON(http.StatusOK, assignment)
}

// Create creates a new assignment with uploaded test files.
func (h *AssignmentHandler) Create(c *gin.Context) {
	var req CreateAssignmentRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Handle file upload
	file, err := c.FormFile("test_files")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "test_files zip is required"})
		return
	}

	assignmentID := uuid.New()

	// Save the uploaded zip to a temp file
	tmpFile := filepath.Join(os.TempDir(), assignmentID.String()+".zip")
	if err := c.SaveUploadedFile(file, tmpFile); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save uploaded file"})
		return
	}
	defer os.Remove(tmpFile)

	// Extract teacher files
	teacherDir, err := h.storage.SaveTeacherFiles(assignmentID.String(), tmpFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Validate the assignment files using the appropriate runner
	r, err := h.runnerManager.Get(req.Language)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := r.ValidateAssignment(teacherDir); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "assignment validation failed: " + err.Error()})
		return
	}

	maxMem := req.MaxMemoryMB
	if maxMem == 0 {
		maxMem = 512
	}
	timeout := req.TimeoutSeconds
	if timeout == 0 {
		timeout = 180
	}

	assignment := models.Assignment{
		ID:              assignmentID,
		Name:            req.Name,
		Description:     req.Description,
		Language:        models.Language(req.Language),
		TeacherID:       middleware.GetUserID(c),
		TeacherFilesDir: teacherDir,
		MaxMemoryMB:     maxMem,
		TimeoutSeconds:  timeout,
	}

	if err := h.db.Create(&assignment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create assignment"})
		return
	}

	// Reload with teacher
	h.db.Preload("Teacher").First(&assignment, "id = ?", assignment.ID)

	c.JSON(http.StatusCreated, assignment)
}

// Update modifies an existing assignment.
func (h *AssignmentHandler) Update(c *gin.Context) {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	var assignment models.Assignment
	if err := h.db.First(&assignment, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "assignment not found"})
		return
	}

	// Only the owner can update
	if assignment.TeacherID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not the assignment owner"})
		return
	}

	type UpdateRequest struct {
		Name           *string `json:"name"`
		Description    *string `json:"description"`
		Active         *bool   `json:"active"`
		MaxMemoryMB    *int    `json:"max_memory_mb"`
		TimeoutSeconds *int    `json:"timeout_seconds"`
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Active != nil {
		updates["active"] = *req.Active
	}
	if req.MaxMemoryMB != nil {
		updates["max_memory_mb"] = *req.MaxMemoryMB
	}
	if req.TimeoutSeconds != nil {
		updates["timeout_seconds"] = *req.TimeoutSeconds
	}

	if err := h.db.Model(&assignment).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update assignment"})
		return
	}

	h.db.Preload("Teacher").First(&assignment, "id = ?", id)
	c.JSON(http.StatusOK, assignment)
}

// Delete removes an assignment.
func (h *AssignmentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	userID := middleware.GetUserID(c)

	var assignment models.Assignment
	if err := h.db.First(&assignment, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "assignment not found"})
		return
	}

	if assignment.TeacherID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not the assignment owner"})
		return
	}

	if err := h.db.Delete(&assignment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete assignment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "assignment deleted"})
}
