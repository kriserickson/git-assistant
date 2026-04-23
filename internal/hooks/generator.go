package hooks

import (
	"fmt"
	"io/fs"
	"strings"

	"gitassistant/internal/model"
)

type Plan struct {
	Hooks []model.HookType
	Tasks []model.Task
}

type FileSpec struct {
	Name    string
	Content string
	Mode    fs.FileMode
}

type ValidationSpec struct {
	FileName string
	Content  string
	Command  []string
}

type GeneratedHook struct {
	InstallFiles     []FileSpec
	ManagedFileNames []string
	Validation       ValidationSpec
}

func Generate(plan Plan) (GeneratedHook, error) {
	if len(plan.Tasks) == 0 {
		return GeneratedHook{}, fmt.Errorf("at least one task is required")
	}

	hooksToInstall, err := model.NormalizeHookTypes(plan.Hooks)
	if err != nil {
		return GeneratedHook{}, err
	}
	if len(hooksToInstall) == 0 {
		return GeneratedHook{}, fmt.Errorf("at least one hook is required")
	}

	body := buildShScript(plan.Tasks)
	installFiles := make([]FileSpec, 0, len(hooksToInstall))
	managedFileNames := make([]string, 0, len(hooksToInstall)*3)
	for _, hook := range hooksToInstall {
		fileName := string(hook)
		installFiles = append(installFiles, FileSpec{
			Name:    fileName,
			Content: body,
			Mode:    0o755,
		})
		managedFileNames = append(managedFileNames,
			fileName,
			fileName+".gitassistant.cmd",
			fileName+".gitassistant.ps1",
		)
	}

	return GeneratedHook{
		InstallFiles:     installFiles,
		ManagedFileNames: managedFileNames,
		Validation: ValidationSpec{
			FileName: "validate-hook.sh",
			Content:  body,
			Command:  []string{"sh"},
		},
	}, nil
}

func buildShScript(tasks []model.Task) string {
	var builder strings.Builder
	builder.WriteString("#!/bin/sh\n")
	builder.WriteString("set -eu\n\n")
	builder.WriteString("repo_root=\"$(git rev-parse --show-toplevel 2>/dev/null || pwd)\"\n")
	builder.WriteString("cd \"$repo_root\"\n\n")

	for _, task := range tasks {
		builder.WriteString("printf '%s\\n' ")
		builder.WriteString(shQuote("Running: " + task.Command))
		builder.WriteString("\n")
		builder.WriteString(task.Command)
		builder.WriteString("\n\n")
	}

	return builder.String()
}

func shQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}
