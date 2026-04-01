package services

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// StorageService handles file operations for uploads and teacher files.
type StorageService struct {
	uploadDir  string
	buildDir   string
	teacherDir string
}

func NewStorageService(uploadDir, buildDir, teacherDir string) *StorageService {
	// Ensure directories exist
	os.MkdirAll(uploadDir, 0755)
	os.MkdirAll(buildDir, 0755)
	os.MkdirAll(teacherDir, 0755)

	return &StorageService{
		uploadDir:  uploadDir,
		buildDir:   buildDir,
		teacherDir: teacherDir,
	}
}

// SaveUpload saves an uploaded zip file and returns the directory where it was extracted.
func (s *StorageService) SaveUpload(submissionID string, zipPath string) (string, error) {
	destDir := filepath.Join(s.uploadDir, submissionID)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	if err := extractZip(zipPath, destDir); err != nil {
		os.RemoveAll(destDir)
		return "", fmt.Errorf("failed to extract zip: %w", err)
	}

	// If the zip contains a single root directory, move its contents up
	entries, _ := os.ReadDir(destDir)
	if len(entries) == 1 && entries[0].IsDir() {
		singleDir := filepath.Join(destDir, entries[0].Name())
		tmpDir := destDir + "_tmp"
		os.Rename(singleDir, tmpDir)
		os.RemoveAll(destDir)
		os.Rename(tmpDir, destDir)
	}

	return destDir, nil
}

// SaveTeacherFiles saves teacher test files for an assignment.
func (s *StorageService) SaveTeacherFiles(assignmentID string, zipPath string) (string, error) {
	destDir := filepath.Join(s.teacherDir, assignmentID)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create teacher directory: %w", err)
	}

	if err := extractZip(zipPath, destDir); err != nil {
		os.RemoveAll(destDir)
		return "", fmt.Errorf("failed to extract zip: %w", err)
	}

	// If the zip contains a single root directory, move its contents up
	entries, _ := os.ReadDir(destDir)
	if len(entries) == 1 && entries[0].IsDir() {
		singleDir := filepath.Join(destDir, entries[0].Name())
		tmpDir := destDir + "_tmp"
		os.Rename(singleDir, tmpDir)
		os.RemoveAll(destDir)
		os.Rename(tmpDir, destDir)
	}

	return destDir, nil
}

// PrepareBuildDir creates a clean build directory for a submission.
func (s *StorageService) PrepareBuildDir(submissionID string) (string, error) {
	buildDir := filepath.Join(s.buildDir, submissionID)
	os.RemoveAll(buildDir)
	if err := os.MkdirAll(buildDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create build directory: %w", err)
	}
	return buildDir, nil
}

// CleanupBuild removes the build directory for a submission.
func (s *StorageService) CleanupBuild(submissionID string) {
	os.RemoveAll(filepath.Join(s.buildDir, submissionID))
}

// CleanupUpload removes the upload directory for a submission.
func (s *StorageService) CleanupUpload(submissionID string) {
	os.RemoveAll(filepath.Join(s.uploadDir, submissionID))
}

// extractZip extracts a zip file to a destination directory.
func extractZip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("failed to open zip: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		// Security: prevent path traversal
		name := f.Name
		if strings.Contains(name, "..") {
			continue
		}

		fpath := filepath.Join(destDir, name)

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, 0755)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		outFile, err := os.Create(fpath)
		if err != nil {
			rc.Close()
			return err
		}

		_, err = io.Copy(outFile, rc)
		rc.Close()
		outFile.Close()

		if err != nil {
			return err
		}
	}

	return nil
}
