package runner

import "time"

type SuiteType string

const (
	SuiteUnit        SuiteType = "unit"
	SuiteIntegration SuiteType = "integration"
	SuiteSmoke       SuiteType = "smoke"
	SuiteReality     SuiteType = "reality"
	SuiteLint        SuiteType = "lint"
)

type TestResult struct {
	Name     string
	Passed   bool
	Duration time.Duration
	Error    string
}

type TestFile struct {
	Name     string
	Path     string
	Type     SuiteType
	Package  string
	Tags     []string
	Timeout  string
	Tests    []TestResult
	Passed   int
	Failed   int
	Total    int
	Running  bool
	Finished bool
}

type SuiteGroup struct {
	Type     SuiteType
	Label    string
	Color    string
	Files    []*TestFile
	Total    int
	Passed   int
	Failed   int
	Running  bool
	Finished bool
}

type TestRunStats struct {
	TotalFiles   int
	PassedFiles  int
	FailedFiles  int
	TotalTests   int
	PassedTests  int
	FailedTests  int
	StartTime    time.Time
	Elapsed      time.Duration
}

type ModelState int

const (
	StateIdle     ModelState = iota
	StateRunning  ModelState = iota
	StateDetail   ModelState = iota
	StateFinished ModelState = iota
)
