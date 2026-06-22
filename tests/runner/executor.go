package runner

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Executor struct {
	ProjectRoot string
}

func NewExecutor(projectRoot string) *Executor {
	return &Executor{ProjectRoot: projectRoot}
}

func (e *Executor) RunTestFile(file *TestFile) error {
	tag := string(file.Type)

	relPath := filepath.Join("tests", "suites", file.Path)

	args := []string{"test", "-tags", tag, "-count=1", "-v", relPath}
	if file.Timeout != "" {
		args = append(args, "-timeout", file.Timeout)
	}

	cmd := exec.Command("go", args...)
	cmd.Dir = e.ProjectRoot

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	elapsed := time.Since(start)

	output := stdout.String()
	if stderr.Len() > 0 {
		output += "\n" + stderr.String()
	}

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "--- ") {
			parts := strings.SplitN(line, " ", 3)
			if len(parts) >= 3 {
				result := TestResult{
					Name:     strings.TrimPrefix(parts[2], "Test"),
					Duration: elapsed,
				}
				if parts[1] == "PASS" {
					result.Passed = true
				}
				if parts[1] == "FAIL" && len(parts) > 3 {
					result.Error = parts[3]
				}
				file.Tests = append(file.Tests, result)
				file.Total++
				if result.Passed {
					file.Passed++
				} else {
					file.Failed++
				}
			}
		}
	}

	file.Running = false
	file.Finished = true
	if err != nil && !strings.Contains(output, "PASS") {
		return fmt.Errorf("test failed: %v\n%s", err, output)
	}
	return nil
}

func (e *Executor) RunSuite(suite *SuiteGroup) {
	suite.Running = true
	for _, file := range suite.Files {
		file.Running = true
		e.RunTestFile(file)
	}
	suite.Running = false
	suite.Finished = true
}
