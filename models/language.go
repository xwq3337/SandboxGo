package models

type LanguageConfig struct {
	CompileCmd    string
	RunCmd        string
	AllowSysCalls []string
}
