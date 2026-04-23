package model

import "fmt"

type ProjectType string

const (
	ProjectDotNet ProjectType = "dotnet"
	ProjectNode   ProjectType = "node"
	ProjectPython ProjectType = "python"
)

func (p ProjectType) DisplayName() string {
	switch p {
	case ProjectDotNet:
		return ".NET"
	case ProjectNode:
		return "Node"
	case ProjectPython:
		return "Python"
	default:
		return string(p)
	}
}

type HookType string

const (
	HookPreCommit HookType = "pre-commit"
	HookPrePush   HookType = "pre-push"
)

type ShellType string

const (
	ShellSh         ShellType = "sh"
	ShellPowerShell ShellType = "powershell"
	ShellCmd        ShellType = "cmd"
)

type Task struct {
	Name    string `json:"name"`
	Command string `json:"command"`
}

type TaskTemplate struct {
	Name        string      `json:"name"`
	ProjectType ProjectType `json:"projectType"`
	Hooks       []HookType  `json:"hooks,omitempty"`
	Tasks       []Task      `json:"tasks"`
}

func AllHookTypes() []HookType {
	return []HookType{HookPreCommit, HookPrePush}
}

func NormalizeHookTypes(hooks []HookType) ([]HookType, error) {
	requested := map[HookType]bool{}
	for _, hook := range hooks {
		switch hook {
		case HookPreCommit, HookPrePush:
			requested[hook] = true
		default:
			return nil, fmt.Errorf("unsupported hook type %q", hook)
		}
	}

	normalized := make([]HookType, 0, len(requested))
	for _, hook := range AllHookTypes() {
		if requested[hook] {
			normalized = append(normalized, hook)
		}
	}

	return normalized, nil
}
