package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// GolangRunner handles Go submissions using `go test`.
type GolangRunner struct{}

func (r *GolangRunner) Language() string { return "golang" }

func (r *GolangRunner) ValidateAssignment(assignmentDir string) error {
	// Check for go.mod
	if !fileExists(filepath.Join(assignmentDir, "go.mod")) {
		return fmt.Errorf("go assignment must contain a go.mod file")
	}

	// Check for test files
	hasTests := false
	filepath.Walk(assignmentDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), "_test.go") {
			hasTests = true
		}
		return nil
	})

	if !hasTests {
		return fmt.Errorf("go assignment must contain at least one test file (*_test.go)")
	}

	return nil
}

func (r *GolangRunner) PrepareSubmission(studentDir, teacherDir, buildDir string) error {
	// Copy teacher go.mod and go.sum to build dir
	for _, f := range []string{"go.mod", "go.sum"} {
		src := filepath.Join(teacherDir, f)
		if fileExists(src) {
			if err := copyFile(src, filepath.Join(buildDir, f)); err != nil {
				return fmt.Errorf("failed to copy %s: %w", f, err)
			}
		}
	}

	// Copy student .go source files (non-test files)
	if err := copyGoFiles(studentDir, buildDir, false); err != nil {
		return fmt.Errorf("failed to copy student files: %w", err)
	}

	// Copy teacher test files
	if err := copyGoFiles(teacherDir, buildDir, true); err != nil {
		return fmt.Errorf("failed to copy teacher files: %w", err)
	}

	return nil
}

func (r *GolangRunner) RunTests(buildDir string, config RunConfig) (*TestResult, error) {
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	// First, ensure dependencies are resolved
	modCmd := exec.CommandContext(ctx, "go", "mod", "tidy")
	modCmd.Dir = buildDir
	modCmd.Run() // Best-effort; may fail if no external deps

	// Run tests with JSON output for structured parsing
	cmd := exec.CommandContext(ctx, "go", "test", "./...",
		"-json",
		"-count=1",
		fmt.Sprintf("-timeout=%s", config.Timeout.String()),
	)
	cmd.Dir = buildDir
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("GOMEMLIMIT=%dMiB", config.MaxMemoryMB),
	)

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
		result.CompileError = "build timed out"
		return result, nil
	}

	// Parse JSON output from `go test -json`
	tests, parseErr := parseGoTestJSON(stdout.Bytes())
	if parseErr != nil {
		if err != nil {
			// Check if it's a compilation error
			compileErr := extractGoCompileError(stderr.String())
			if compileErr != "" {
				result.CompileError = compileErr
			} else {
				result.CompileError = stderr.String()
			}
		}
		return result, nil
	}

	result.Tests = tests
	for _, t := range tests {
		result.TotalTests++
		if t.Passed {
			result.PassedTests++
		} else {
			result.FailedTests++
		}
	}
	result.Success = result.FailedTests == 0 && result.CompileError == ""

	return result, nil
}

// goTestEvent represents a single line of `go test -json` output.
type goTestEvent struct {
	Time    time.Time `json:"Time"`
	Action  string    `json:"Action"`
	Package string    `json:"Package"`
	Test    string    `json:"Test"`
	Elapsed float64   `json:"Elapsed"`
	Output  string    `json:"Output"`
}

func parseGoTestJSON(data []byte) ([]TestCase, error) {
	var tests []TestCase
	testOutputs := make(map[string]string) // test name -> accumulated output
	testResults := make(map[string]bool)   // test name -> passed

	lines := bytes.Split(data, []byte("\n"))
	for _, line := range lines {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		var event goTestEvent
		if err := json.Unmarshal(line, &event); err != nil {
			continue
		}

		if event.Test == "" {
			continue // Package-level event, skip
		}

		key := event.Package + "/" + event.Test

		switch event.Action {
		case "output":
			testOutputs[key] += event.Output
		case "pass":
			testResults[key] = true
			tests = append(tests, TestCase{
				Name:      event.Test,
				ClassName: event.Package,
				Passed:    true,
				Duration:  time.Duration(event.Elapsed * float64(time.Second)),
			})
		case "fail":
			testResults[key] = false
			tests = append(tests, TestCase{
				Name:      event.Test,
				ClassName: event.Package,
				Passed:    false,
				Error:     strings.TrimSpace(testOutputs[key]),
				Duration:  time.Duration(event.Elapsed * float64(time.Second)),
			})
		}
	}

	if len(tests) == 0 {
		return nil, fmt.Errorf("no test results found in go test output")
	}

	return tests, nil
}

func extractGoCompileError(output string) string {
	lines := strings.Split(output, "\n")
	var errorLines []string
	for _, line := range lines {
		if strings.Contains(line, ".go:") && (strings.Contains(line, "syntax error") ||
			strings.Contains(line, "undefined") ||
			strings.Contains(line, "cannot") ||
			strings.Contains(line, "imported and not used") ||
			strings.Contains(line, "declared and not used")) {
			errorLines = append(errorLines, line)
		}
	}
	if len(errorLines) > 0 {
		return strings.Join(errorLines, "\n")
	}
	return ""
}

// copyGoFiles copies .go files from src to dst.
// If testsOnly is true, only copies _test.go files.
// If testsOnly is false, copies non-test .go files.
func copyGoFiles(src, dst string, testsOnly bool) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}

		isTest := strings.HasSuffix(info.Name(), "_test.go")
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
