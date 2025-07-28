package models

import "sandbox/utils/jsonx"

type InputStruct struct {
	SubmissionID    string          `json:"submission_id"`
	Language        string          `json:"language"`
	Code            string          `json:"code"`
	TestCases       []TestCase      `json:"testcases"`
	ResourcesLimits ResourcesLimits `json:"resources_limits"`
	Message         string          `json:"message"`
	SeccompProfile  string          `json:"seccomp_profile"`
}

type TestCase struct {
	CaseID   int    `json:"case_id"`
	Stdin    string `json:"stdin"`
	Expected string `json:"expected"`
}

func (i InputStruct) String() string {
	jsonBytes, _ := jsonx.MarshalIndent(
		i,
		"",
		"  ",
	)
	return string(jsonBytes)
}

func GetCppTest() *InputStruct {
	return &InputStruct{
		SubmissionID: "1234567890",
		Language:     "cpp",
		Code:         "#include <iostream>\nint main(){int a,b,c;std::cin>>a>>b>>c;std::cout<<a+b+c<<std::endl;return 0;}",
		TestCases: []TestCase{
			{CaseID: 1, Stdin: "1 2 3", Expected: "6"},
			{CaseID: 2, Stdin: "4 5 6", Expected: "15"},
		},
		ResourcesLimits: ResourcesLimits{
			CpuTime:     1,
			MemoryBytes: 64 * 1024 * 1024,
		},
		Message:        "",
		SeccompProfile: "cpp",
	}
}
func GetPythonTest() *InputStruct {
	return &InputStruct{
		SubmissionID: "1234567890",
		Language:     "python3",
		Code:         "a,b=map(int,input().split())\nprint(a+b)",
		TestCases: []TestCase{
			{CaseID: 1, Stdin: "1 2", Expected: "3"},
			{CaseID: 2, Stdin: "4 5", Expected: "9"},
			{CaseID: 3, Stdin: "10 20", Expected: "30"},
		},
		ResourcesLimits: ResourcesLimits{
			CpuTime:     1,
			MemoryBytes: 128 * 1024 * 1024,
		},
		Message:        "",
		SeccompProfile: "python",
	}
}

func GetGoTest() *InputStruct {
	return &InputStruct{
		SubmissionID: "1234567890",
		Language:     "go",
		Code:         "package main; func main() { println(1+2+3) }",
		TestCases: []TestCase{
			{CaseID: 1, Stdin: "", Expected: "6"},
		},
		ResourcesLimits: ResourcesLimits{
			CpuTime:     1,
			MemoryBytes: 128 * 1024 * 1024,
		},
		Message:        "",
		SeccompProfile: "go",
	}
}
func GetJavaTest() *InputStruct {
	return &InputStruct{
		SubmissionID: "1234567890",
		Language:     "java",
		Code:         "public class Main { public static void main(String[] args) { System.out.println(1+2+3); } }",
		TestCases: []TestCase{
			{CaseID: 1, Stdin: "", Expected: "6"},
		},
		ResourcesLimits: ResourcesLimits{
			CpuTime:     1,
			MemoryBytes: 128 * 1024 * 1024,
		},
		Message:        "",
		SeccompProfile: "java",
	}
}
func GetRustTest() *InputStruct {
	return &InputStruct{
		SubmissionID: "1234567890",
		Language:     "rust",
		Code:         "fn main() { println!(\"1+2+3\"); }",
		TestCases: []TestCase{
			{CaseID: 1, Stdin: "", Expected: "6"},
		},
		ResourcesLimits: ResourcesLimits{
			CpuTime:     1,
			MemoryBytes: 128 * 1024 * 1024,
		},
		Message:        "",
		SeccompProfile: "rust",
	}
}
