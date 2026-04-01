package runner

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// JavaRunner handles Java submissions using Maven or Gradle.
type JavaRunner struct{}

func (r *JavaRunner) Language() string { return "java" }

func (r *JavaRunner) ValidateAssignment(assignmentDir string) error {
	// Check for either pom.xml or build.gradle
	hasMaven := fileExists(filepath.Join(assignmentDir, "pom.xml"))
	hasGradle := fileExists(filepath.Join(assignmentDir, "build.gradle")) ||
		fileExists(filepath.Join(assignmentDir, "build.gradle.kts"))

	if !hasMaven && !hasGradle {
		return fmt.Errorf("java assignment must contain pom.xml or build.gradle")
	}

	// Check for test files
	hasTests := false
	filepath.Walk(assignmentDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".java") &&
			(strings.HasPrefix(info.Name(), "Test") || strings.HasSuffix(info.Name(), "Test.java")) {
			hasTests = true
		}
		return nil
	})

	if !hasTests {
		return fmt.Errorf("java assignment must contain at least one test file (Test*.java or *Test.java)")
	}

	return nil
}

func (r *JavaRunner) PrepareSubmission(studentDir, teacherDir, buildDir string) error {
	// Detect build system from teacher files
	isMaven := fileExists(filepath.Join(teacherDir, "pom.xml"))

	if isMaven {
		return r.prepareMaven(studentDir, teacherDir, buildDir)
	}
	return r.prepareGradle(studentDir, teacherDir, buildDir)
}

func (r *JavaRunner) prepareMaven(studentDir, teacherDir, buildDir string) error {
	// Create Maven standard directory layout
	srcMainJava := filepath.Join(buildDir, "src", "main", "java")
	srcTestJava := filepath.Join(buildDir, "src", "test", "java")

	if err := os.MkdirAll(srcMainJava, 0755); err != nil {
		return fmt.Errorf("failed to create src/main/java: %w", err)
	}
	if err := os.MkdirAll(srcTestJava, 0755); err != nil {
		return fmt.Errorf("failed to create src/test/java: %w", err)
	}

	// Copy student source files to src/main/java (and student tests to src/test/java)
	if err := copyJavaFiles(studentDir, srcMainJava, srcTestJava); err != nil {
		return fmt.Errorf("failed to copy student files: %w", err)
	}

	// Copy teacher test files to src/test/java
	if err := copyJavaFiles(teacherDir, "", srcTestJava); err != nil {
		return fmt.Errorf("failed to copy teacher files: %w", err)
	}

	// Copy pom.xml
	if err := copyFile(filepath.Join(teacherDir, "pom.xml"), filepath.Join(buildDir, "pom.xml")); err != nil {
		return fmt.Errorf("failed to copy pom.xml: %w", err)
	}

	return nil
}

func (r *JavaRunner) prepareGradle(studentDir, teacherDir, buildDir string) error {
	srcMainJava := filepath.Join(buildDir, "src", "main", "java")
	srcTestJava := filepath.Join(buildDir, "src", "test", "java")

	if err := os.MkdirAll(srcMainJava, 0755); err != nil {
		return fmt.Errorf("failed to create src/main/java: %w", err)
	}
	if err := os.MkdirAll(srcTestJava, 0755); err != nil {
		return fmt.Errorf("failed to create src/test/java: %w", err)
	}

	// Copy student files
	if err := copyJavaFiles(studentDir, srcMainJava, srcTestJava); err != nil {
		return fmt.Errorf("failed to copy student files: %w", err)
	}

	// Copy teacher test files
	if err := copyJavaFiles(teacherDir, "", srcTestJava); err != nil {
		return fmt.Errorf("failed to copy teacher files: %w", err)
	}

	// Copy build files
	for _, f := range []string{"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts", "gradlew", "gradlew.bat"} {
		src := filepath.Join(teacherDir, f)
		if fileExists(src) {
			if err := copyFile(src, filepath.Join(buildDir, f)); err != nil {
				return fmt.Errorf("failed to copy %s: %w", f, err)
			}
		}
	}

	// Copy gradle wrapper directory if exists
	gradleWrapper := filepath.Join(teacherDir, "gradle")
	if dirExists(gradleWrapper) {
		if err := copyDir(gradleWrapper, filepath.Join(buildDir, "gradle")); err != nil {
			return fmt.Errorf("failed to copy gradle wrapper: %w", err)
		}
	}

	return nil
}

func (r *JavaRunner) RunTests(buildDir string, config RunConfig) (*TestResult, error) {
	start := time.Now()

	isMaven := fileExists(filepath.Join(buildDir, "pom.xml"))

	var cmd *exec.Cmd
	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	if isMaven {
		cmd = exec.CommandContext(ctx, "mvn", "clean", "test", "-B", "-q",
			fmt.Sprintf("-Dmaven.test.failure.ignore=true"))
	} else {
		// Use gradlew if available, otherwise gradle
		gradlew := filepath.Join(buildDir, "gradlew")
		if fileExists(gradlew) {
			os.Chmod(gradlew, 0755)
			cmd = exec.CommandContext(ctx, "./gradlew", "clean", "test", "--no-daemon")
		} else {
			cmd = exec.CommandContext(ctx, "gradle", "clean", "test", "--no-daemon")
		}
	}

	cmd.Dir = buildDir

	// Set memory limit via MAVEN_OPTS or GRADLE_OPTS
	memOpt := fmt.Sprintf("-Xmx%dm", config.MaxMemoryMB)
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("MAVEN_OPTS=%s", memOpt),
		fmt.Sprintf("GRADLE_OPTS=%s", memOpt),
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

	// Parse Surefire XML reports (Maven) or Gradle test XML reports
	var reportDir string
	if isMaven {
		reportDir = filepath.Join(buildDir, "target", "surefire-reports")
	} else {
		reportDir = filepath.Join(buildDir, "build", "test-results", "test")
	}

	tests, parseErr := parseJUnitXML(reportDir)
	if parseErr != nil {
		// If we can't parse test results and the build failed, it's likely a compile error
		if err != nil {
			result.CompileError = extractJavaCompileError(rawOutput)
			if result.CompileError == "" {
				result.CompileError = rawOutput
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

// --- JUnit XML parsing ---

type junitTestSuites struct {
	XMLName xml.Name         `xml:"testsuites"`
	Suites  []junitTestSuite `xml:"testsuite"`
}

type junitTestSuite struct {
	XMLName   xml.Name        `xml:"testsuite"`
	Name      string          `xml:"name,attr"`
	Tests     int             `xml:"tests,attr"`
	Failures  int             `xml:"failures,attr"`
	Errors    int             `xml:"errors,attr"`
	Time      float64         `xml:"time,attr"`
	TestCases []junitTestCase `xml:"testcase"`
}

type junitTestCase struct {
	Name      string        `xml:"name,attr"`
	ClassName string        `xml:"classname,attr"`
	Time      float64       `xml:"time,attr"`
	Failure   *junitFailure `xml:"failure"`
	Error     *junitError   `xml:"error"`
	Skipped   *struct{}     `xml:"skipped"`
}

type junitFailure struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Body    string `xml:",chardata"`
}

type junitError struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Body    string `xml:",chardata"`
}

func parseJUnitXML(reportDir string) ([]TestCase, error) {
	if !dirExists(reportDir) {
		return nil, fmt.Errorf("report directory does not exist: %s", reportDir)
	}

	var allTests []TestCase

	entries, err := os.ReadDir(reportDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read report directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".xml") {
			continue
		}

		filePath := filepath.Join(reportDir, entry.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		tests, err := parseJUnitFile(data)
		if err != nil {
			continue
		}
		allTests = append(allTests, tests...)
	}

	if len(allTests) == 0 {
		return nil, fmt.Errorf("no test results found")
	}

	return allTests, nil
}

func parseJUnitFile(data []byte) ([]TestCase, error) {
	// Try parsing as <testsuite> first (single suite)
	var suite junitTestSuite
	if err := xml.Unmarshal(data, &suite); err == nil && len(suite.TestCases) > 0 {
		return convertTestCases(suite), nil
	}

	// Try parsing as <testsuites> (multiple suites)
	var suites junitTestSuites
	if err := xml.Unmarshal(data, &suites); err == nil && len(suites.Suites) > 0 {
		var all []TestCase
		for _, s := range suites.Suites {
			all = append(all, convertTestCases(s)...)
		}
		return all, nil
	}

	return nil, fmt.Errorf("unable to parse JUnit XML")
}

func convertTestCases(suite junitTestSuite) []TestCase {
	var tests []TestCase
	for _, tc := range suite.TestCases {
		if tc.Skipped != nil {
			continue
		}

		test := TestCase{
			Name:      tc.Name,
			ClassName: tc.ClassName,
			Passed:    tc.Failure == nil && tc.Error == nil,
			Duration:  time.Duration(tc.Time * float64(time.Second)),
		}

		if tc.Failure != nil {
			test.Error = tc.Failure.Message
			if test.Error == "" {
				test.Error = tc.Failure.Body
			}
		} else if tc.Error != nil {
			test.Error = tc.Error.Message
			if test.Error == "" {
				test.Error = tc.Error.Body
			}
		}

		tests = append(tests, test)
	}
	return tests
}

func extractJavaCompileError(output string) string {
	lines := strings.Split(output, "\n")
	var errorLines []string
	capturing := false

	for _, line := range lines {
		if strings.Contains(line, "COMPILATION ERROR") || strings.Contains(line, "compiler error") {
			capturing = true
		}
		if capturing {
			errorLines = append(errorLines, line)
			if len(errorLines) > 50 {
				break
			}
		}
	}

	if len(errorLines) > 0 {
		return strings.Join(errorLines, "\n")
	}
	return ""
}

// copyJavaFiles copies .java files from src, putting test files (Test*.java) into testDst
// and regular files into mainDst. If mainDst is empty, all files go to testDst.
func copyJavaFiles(src, mainDst, testDst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}

		// Skip non-Java files (but allow pom.xml, etc.)
		if !strings.HasSuffix(info.Name(), ".java") {
			return nil
		}

		relPath, _ := filepath.Rel(src, path)

		// Determine destination: is it a test file?
		isTest := strings.HasPrefix(info.Name(), "Test") ||
			strings.HasSuffix(info.Name(), "Test.java") ||
			strings.HasPrefix(info.Name(), "TestTeacher")

		var dst string
		if mainDst == "" || isTest {
			dst = filepath.Join(testDst, relPath)
		} else {
			dst = filepath.Join(mainDst, relPath)
		}

		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		return copyFile(path, dst)
	})
}
