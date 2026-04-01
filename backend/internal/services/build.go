package services

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/test-forge/test-forge/internal/models"
	"github.com/test-forge/test-forge/internal/runner"
	"gorm.io/gorm"
)

// BuildWorker processes submission builds asynchronously.
type BuildWorker struct {
	db            *gorm.DB
	runnerManager *runner.Manager
	storage       *StorageService
	queue         chan uuid.UUID
	wg            sync.WaitGroup
	poolSize      int
}

func NewBuildWorker(db *gorm.DB, rm *runner.Manager, storage *StorageService, poolSize int) *BuildWorker {
	return &BuildWorker{
		db:            db,
		runnerManager: rm,
		storage:       storage,
		queue:         make(chan uuid.UUID, 100),
		poolSize:      poolSize,
	}
}

// Start launches the worker pool.
func (w *BuildWorker) Start() {
	for i := 0; i < w.poolSize; i++ {
		w.wg.Add(1)
		go w.worker(i)
	}
	log.Printf("Build worker pool started with %d workers", w.poolSize)
}

// Stop gracefully shuts down the worker pool.
func (w *BuildWorker) Stop() {
	close(w.queue)
	w.wg.Wait()
	log.Println("Build worker pool stopped")
}

// Enqueue adds a submission to the build queue.
func (w *BuildWorker) Enqueue(submissionID uuid.UUID) {
	w.queue <- submissionID
}

func (w *BuildWorker) worker(id int) {
	defer w.wg.Done()
	for submissionID := range w.queue {
		log.Printf("[Worker %d] Processing submission %s", id, submissionID)
		w.processSubmission(submissionID)
	}
}

func (w *BuildWorker) processSubmission(submissionID uuid.UUID) {
	// Load submission with assignment
	var submission models.Submission
	if err := w.db.Preload("Assignment").First(&submission, "id = ?", submissionID).Error; err != nil {
		log.Printf("Failed to load submission %s: %v", submissionID, err)
		return
	}

	// Update status to building
	now := time.Now()
	w.db.Model(&submission).Updates(map[string]interface{}{
		"status":           models.StatusBuilding,
		"build_started_at": now,
	})

	// Get the runner for this language
	r, err := w.runnerManager.Get(string(submission.Assignment.Language))
	if err != nil {
		w.failSubmission(&submission, fmt.Sprintf("No runner for language: %s", submission.Assignment.Language))
		return
	}

	// Prepare build directory
	buildDir, err := w.storage.PrepareBuildDir(submissionID.String())
	if err != nil {
		w.failSubmission(&submission, fmt.Sprintf("Failed to prepare build directory: %v", err))
		return
	}

	// Prepare submission (merge student + teacher files)
	err = r.PrepareSubmission(submission.SubmissionDir, submission.Assignment.TeacherFilesDir, buildDir)
	if err != nil {
		w.failSubmission(&submission, fmt.Sprintf("Failed to prepare submission: %v", err))
		// Save structure report
		w.db.Create(&models.SubmissionReport{
			SubmissionID: submissionID,
			Indicator:    models.IndicatorStructure,
			Status:       models.ReportNOK,
			Message:      err.Error(),
		})
		return
	}

	// Structure check passed
	w.db.Create(&models.SubmissionReport{
		SubmissionID: submissionID,
		Indicator:    models.IndicatorStructure,
		Status:       models.ReportOK,
	})

	// Run tests
	timeout := time.Duration(submission.Assignment.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 180 * time.Second
	}
	maxMem := submission.Assignment.MaxMemoryMB
	if maxMem == 0 {
		maxMem = 512
	}

	result, err := r.RunTests(buildDir, runner.RunConfig{
		Timeout:     timeout,
		MaxMemoryMB: maxMem,
	})
	if err != nil {
		w.failSubmission(&submission, fmt.Sprintf("Failed to run tests: %v", err))
		return
	}

	// Save build log
	w.db.Create(&models.BuildLog{
		SubmissionID: submissionID,
		RawOutput:    result.RawOutput,
	})

	// Save compilation report
	if result.CompileError != "" {
		w.db.Create(&models.SubmissionReport{
			SubmissionID: submissionID,
			Indicator:    models.IndicatorCompilation,
			Status:       models.ReportNOK,
			Message:      result.CompileError,
		})
		w.failSubmission(&submission, "Compilation failed")
		return
	}

	w.db.Create(&models.SubmissionReport{
		SubmissionID: submissionID,
		Indicator:    models.IndicatorCompilation,
		Status:       models.ReportOK,
	})

	// Save test results
	for _, tc := range result.Tests {
		w.db.Create(&models.TestReport{
			SubmissionID: submissionID,
			TestName:     tc.Name,
			ClassName:    tc.ClassName,
			Passed:       tc.Passed,
			ErrorMessage: tc.Error,
			DurationMs:   tc.Duration.Milliseconds(),
		})
	}

	// Save test summary report
	testStatus := models.ReportOK
	if result.FailedTests > 0 {
		testStatus = models.ReportNOK
	}
	w.db.Create(&models.SubmissionReport{
		SubmissionID: submissionID,
		Indicator:    models.IndicatorTests,
		Status:       testStatus,
		Progress:     result.PassedTests,
		Goal:         result.TotalTests,
		Message:      fmt.Sprintf("%d/%d tests passed", result.PassedTests, result.TotalTests),
	})

	// Update submission status
	finishedAt := time.Now()
	status := models.StatusValidated
	if result.FailedTests > 0 {
		status = models.StatusFailed
	}

	w.db.Model(&submission).Updates(map[string]interface{}{
		"status":            status,
		"build_finished_at": finishedAt,
		"status_message":    fmt.Sprintf("%d/%d tests passed", result.PassedTests, result.TotalTests),
	})

	log.Printf("Submission %s completed: %s (%d/%d tests passed)",
		submissionID, status, result.PassedTests, result.TotalTests)
}

func (w *BuildWorker) failSubmission(submission *models.Submission, message string) {
	finishedAt := time.Now()
	w.db.Model(submission).Updates(map[string]interface{}{
		"status":            models.StatusFailed,
		"status_message":    message,
		"build_finished_at": finishedAt,
	})
	log.Printf("Submission %s failed: %s", submission.ID, message)
}
