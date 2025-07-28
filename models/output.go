package models

import "encoding/json"

type OutputResult struct {
	SubmissionID string           `json:"submission_id"`
	Language     string           `json:"language"`
	Code         string           `json:"code"`
	Verdict      Verdict          `json:"verdict"` // AC, WA, TLE, MLE, RE, CE, etc.
	MaxTime      int              `json:"max_time"`
	MaxMemory    int              `json:"max_memory"`
	Result       []TestCaseResult `json:"result"`
}

type TestCaseResult struct {
	CaseID string  `json:"case_id"`
	Stdin  string  `json:"stdin"`
	Stdout string  `json:"stdout"`
	Stderr string  `json:"stderr"`
	Status Verdict `json:"status"`
	Time   int     `json:"time"`
	Memory int     `json:"memory"`
}

func (o *OutputResult) String() string {
	jsonBytes, _ := json.MarshalIndent(o, "", "  ")
	return string(jsonBytes)
}

type ExecutionStatus string

type ExecutionResult struct {
	ExecutionStatus ExecutionStatus // TLE,MLE,RE,CE,SE,RSC
	MemoryUsage     int
	CpuUsage        int
	Stdout          string
	Stderr          string
	Error           string
}
type Verdict string

const (
	Accepted             Verdict = "Accepted"
	WrongAnswer          Verdict = "WrongAnswer"
	TimeLimitExceeded    Verdict = "TimeLimitExceeded"
	MemoryLimitExceeded  Verdict = "MemoryLimitExceeded"
	RuntimeError         Verdict = "RuntimeError"
	RestrictedSystemCall Verdict = "RestrictedSystemCall"
	CompilationError     Verdict = "CompilationError"
	SystemError          Verdict = "SystemError"
)
