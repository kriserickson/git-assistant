package app

import (
	"testing"

	"gitassistant/internal/detect"
	"gitassistant/internal/model"
)

func TestPredefinedTasksDotNetIncludesCSharpierCurrentDirectory(t *testing.T) {
	tasks := predefinedTasks(model.ProjectDotNet, detect.RepoInfo{})

	found := false
	for _, task := range tasks {
		if task.Name != "dotnet csharpier format" {
			continue
		}

		found = true
		if task.Command != "dotnet csharpier format ." {
			t.Fatalf("expected csharpier command to target current directory, got %q", task.Command)
		}
	}

	if !found {
		t.Fatal("expected dotnet csharpier format task to be present")
	}
}
