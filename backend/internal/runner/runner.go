package runner

import (
	"fmt"
	"time"
)

// Runner is the interface that all language-specific test runners must implement.
type Runner interface {
	// Language returns the language identifier.
	Language() string

	// ValidateAssignment checks that the teacher's test files are correctly structured.
	ValidateAssignment(assignmentDir string) error

	// PrepareSubmission merges student code with teacher tests into a build directory.
	PrepareSubmission(studentDir, teacherDir, buildDir string) error

	// RunTests executes tests and returns structured results.
	RunTests(buildDir string, config RunConfig) (*TestResult, error)
}

// RunConfig holds configuration for a test run.
type RunConfig struct {
	Timeout     time.Duration
	MaxMemoryMB int
}

// TestResult holds the aggregate result of running tests.
type TestResult struct {
	Success      bool          `json:"success"`
	CompileError string        `json:"compile_error,omitempty"`
	Tests        []TestCase    `json:"tests"`
	TotalTests   int           `json:"total_tests"`
	PassedTests  int           `json:"passed_tests"`
	FailedTests  int           `json:"failed_tests"`
	Duration     time.Duration `json:"duration"`
	RawOutput    string        `json:"raw_output"`
}

// TestCase holds the result of a single test case.
type TestCase struct {
	Name      string        `json:"name"`
	ClassName string        `json:"class_name,omitempty"`
	Passed    bool          `json:"passed"`
	Error     string        `json:"error,omitempty"`
	Duration  time.Duration `json:"duration"`
}

// Manager is a registry of language runners.
type Manager struct {
	runners map[string]Runner
}

// NewManager creates a new runner manager and registers all built-in runners.
func NewManager() *Manager {
	m := &Manager{
		runners: make(map[string]Runner),
	}

	// Register built-in runners
	m.Register(&JavaRunner{})
	m.Register(&GolangRunner{})
	m.Register(&PythonRunner{})

	return m
}

// Register adds a runner for a specific language.
func (m *Manager) Register(r Runner) {
	m.runners[r.Language()] = r
}

// Get returns the runner for a given language.
func (m *Manager) Get(language string) (Runner, error) {
	r, ok := m.runners[language]
	if !ok {
		return nil, fmt.Errorf("no runner registered for language: %s", language)
	}
	return r, nil
}

// SupportedLanguages returns the list of registered language identifiers.
func (m *Manager) SupportedLanguages() []string {
	langs := make([]string, 0, len(m.runners))
	for lang := range m.runners {
		langs = append(langs, lang)
	}
	return langs
}
