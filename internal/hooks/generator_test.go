package hooks

import (
	"strings"
	"testing"

	"gitassistant/internal/model"
)

func TestGenerateUnixHook(t *testing.T) {
	generated, err := Generate(Plan{
		Hooks: []model.HookType{model.HookPreCommit},
		Tasks: []model.Task{{Name: "dotnet test", Command: "dotnet test"}},
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if len(generated.InstallFiles) != 1 {
		t.Fatalf("expected 1 install file, got %d", len(generated.InstallFiles))
	}

	if !strings.Contains(generated.InstallFiles[0].Content, "dotnet test") {
		t.Fatalf("expected hook content to include dotnet test, got %q", generated.InstallFiles[0].Content)
	}
}

func TestGenerateWindowsPowerShellHook(t *testing.T) {
	generated, err := Generate(Plan{
		Hooks: []model.HookType{model.HookPrePush},
		Tasks: []model.Task{{Name: "npm test", Command: "npm run test"}},
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if len(generated.InstallFiles) != 1 {
		t.Fatalf("expected 1 install file, got %d", len(generated.InstallFiles))
	}

	if !strings.Contains(generated.InstallFiles[0].Content, "#!/bin/sh") {
		t.Fatalf("expected shell hook, got %q", generated.InstallFiles[0].Content)
	}

	if !strings.Contains(generated.InstallFiles[0].Content, "npm run test") {
		t.Fatalf("expected hook content to include npm run test, got %q", generated.InstallFiles[0].Content)
	}

	if len(generated.ManagedFileNames) != 3 {
		t.Fatalf("expected 3 managed filenames, got %d", len(generated.ManagedFileNames))
	}
}

func TestGenerateMultipleHooks(t *testing.T) {
	generated, err := Generate(Plan{
		Hooks: []model.HookType{model.HookPrePush, model.HookPreCommit},
		Tasks: []model.Task{{Name: "dotnet format", Command: "dotnet format"}},
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if len(generated.InstallFiles) != 2 {
		t.Fatalf("expected 2 install files, got %d", len(generated.InstallFiles))
	}

	if generated.InstallFiles[0].Name != string(model.HookPreCommit) {
		t.Fatalf("expected first hook to be %s, got %s", model.HookPreCommit, generated.InstallFiles[0].Name)
	}

	if generated.InstallFiles[1].Name != string(model.HookPrePush) {
		t.Fatalf("expected second hook to be %s, got %s", model.HookPrePush, generated.InstallFiles[1].Name)
	}

	if len(generated.ManagedFileNames) != 6 {
		t.Fatalf("expected 6 managed filenames, got %d", len(generated.ManagedFileNames))
	}
}
