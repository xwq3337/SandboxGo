package models

import "encoding/json"

type OutputResult struct {
	SubmissionID string           `json:"submission_id"`
	Language     string           `json:"language"`
	Code         string           `json:"code"`
	Verdict      string           `json:"verdict"` // AC, WA, TLE, MLE, RE, CE, etc.
	MaxTime      int              `json:"max_time"`
	MaxMemory    int              `json:"max_memory"`
	Result       []TestCaseResult `json:"result"`
}

type TestCaseResult struct {
	CaseID string `json:"case_id"`
	Stdin  string `json:"stdin"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Status string `json:"status"` // AC, WA, TLE, MLE, RE, CE, etc.
	Time   int    `json:"time"`
	Memory int    `json:"memory"`
}

func (o *OutputResult) String() string {
	jsonBytes, _ := json.MarshalIndent(o, "", "  ")
	return string(jsonBytes)
}
