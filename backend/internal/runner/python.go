package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// PythonRunner handles Python submissions using pytest.
type PythonRunner struct{}

func (r *PythonRunner) Language() string { return "python" }

func (r *PythonRunner) ValidateAssignment(assignmentDir string) error {
	// Check for test files
	hasTests := false
	filepath.Walk(assignmentDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".py") &&
			(strings.HasPrefix(info.Name(), "test_") || strings.HasSuffix(info.Name(), "_test.py")) {
			hasTests = true
		}
		return nil
	})

	if !hasTests {
		return fmt.Errorf("python assignment must contain at least one test file (test_*.py or *_test.py)")
	}

	return nil
}

func (r *PythonRunner) PrepareSubmission(studentDir, teacherDir, buildDir string) error {
	// Copy student source files (non-test .py files)
	if err := copyPythonFiles(studentDir, buildDir, false); err != nil {
		return fmt.Errorf("failed to copy student files: %w", err)
	}

	// Copy teacher test files
	if err := copyPythonFiles(teacherDir, buildDir, true); err != nil {
		return fmt.Errorf("failed to copy teacher files: %w", err)
	}

	// Copy requirements.txt if exists
	reqFile := filepath.Join(teacherDir, "requirements.txt")
	if fileExists(reqFile) {
		if err := copyFile(reqFile, filepath.Join(buildDir, "requirements.txt")); err != nil {
			return fmt.Errorf("failed to copy requirements.txt: %w", err)
		}
	}

	// Copy conftest.py if exists (pytest fixtures)
	conftest := filepath.Join(teacherDir, "conftest.py")
	if fileExists(conftest) {
		if err := copyFile(conftest, filepath.Join(buildDir, "conftest.py")); err != nil {
			return fmt.Errorf("failed to copy conftest.py: %w", err)
		}
	}

	// Copy setup.py/setup.cfg/pyproject.toml if exists
	for _, f := range []string{"setup.py", "setup.cfg", "pyproject.toml"} {
		src := filepath.Join(teacherDir, f)
		if fileExists(src) {
			if err := copyFile(src, filepath.Join(buildDir, f)); err != nil {
				return fmt.Errorf("failed to copy %s: %w", f, err)
			}
		}
	}

	return nil
}

func (r *PythonRunner) RunTests(buildDir string, config RunConfig) (*TestResult, error) {
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	// Install requirements if they exist
	reqFile := filepath.Join(buildDir, "requirements.txt")
	if fileExists(reqFile) {
		installCmd := exec.CommandContext(ctx, "pip", "install", "-r", "requirements.txt", "-q")
		installCmd.Dir = buildDir
		installCmd.Run() // Best-effort
	}

	// Run pytest with JUnit XML output
	junitXML := filepath.Join(buildDir, "test-results.xml")
	cmd := exec.CommandContext(ctx, "python", "-m", "pytest",
		"--tb=short",
		"--no-header",
		"-v",
		fmt.Sprintf("--junitxml=%s", junitXML),
		fmt.Sprintf("--timeout=%d", int(config.Timeout.Seconds())),
	)
	cmd.Dir = buildDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	duration := time.Since(start)
	rawOutput := stdout.String() + "\n" + stderr.String()

	result := &TestResult{
		Duration:  duration,
		RawOutput: rawOutput,
	}

	if ctx.Err() == context.DeadlineExceeded {
		result.CompileError = "tests timed out"
		return result, nil
	}

	// Try to parse JUnit XML output from pytest
	if fileExists(junitXML) {
		data, readErr := os.ReadFile(junitXML)
		if readErr == nil {
			tests, parseErr := parseJUnitFile(data)
			if parseErr == nil {
				result.Tests = tests
				for _, t := range tests {
					result.TotalTests++
					if t.Passed {
						result.PassedTests++
					} else {
						result.FailedTests++
					}
				}
				result.Success = result.FailedTests == 0
				return result, nil
			}
		}
	}

	// If JUnit parsing failed, try to extract from pytest output
	if err != nil {
		compileErr := extractPythonError(rawOutput)
		if compileErr != "" {
			result.CompileError = compileErr
		} else {
			result.CompileError = rawOutput
		}
	}

	return result, nil
}

func extractPythonError(output string) string {
	lines := strings.Split(output, "\n")
	var errorLines []string
	capturing := false

	for _, line := range lines {
		if strings.Contains(line, "SyntaxError") ||
			strings.Contains(line, "ModuleNotFoundError") ||
			strings.Contains(line, "ImportError") ||
			strings.Contains(line, "IndentationError") {
			capturing = true
		}
		if capturing {
			errorLines = append(errorLines, line)
		}
	}

	if len(errorLines) > 0 {
		return strings.Join(errorLines, "\n")
	}
	return ""
}

// copyPythonFiles copies .py files from src to dst.
// If testsOnly, only copies test files. Otherwise, copies non-test files.
func copyPythonFiles(src, dst string, testsOnly bool) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".py") {
			return nil
		}

		isTest := strings.HasPrefix(info.Name(), "test_") ||
			strings.HasSuffix(info.Name(), "_test.py")

		if testsOnly && !isTest {
			return nil
		}
		if !testsOnly && isTest {
			return nil
		}

		relPath, _ := filepath.Rel(src, path)
		dstPath := filepath.Join(dst, relPath)

		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			return err
		}
		return copyFile(path, dstPath)
	})
}
