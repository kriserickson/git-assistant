package detect

import (
	"os"
	"path/filepath"
	"testing"

	"gitassistant/internal/model"
)

func TestOrderedProjectTypes(t *testing.T) {
	types := orderedProjectTypes(map[model.ProjectType]bool{
		model.ProjectPython: true,
		model.ProjectDotNet: true,
	})

	if len(types) != 2 {
		t.Fatalf("expected 2 project types, got %d", len(types))
	}

	if types[0] != model.ProjectDotNet || types[1] != model.ProjectPython {
		t.Fatalf("unexpected project type order: %#v", types)
	}
}

func TestParsePackageJSON(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "package.json")
	content := `{
  "packageManager": "pnpm@9.0.0",
  "scripts": {
    "lint": "eslint .",
    "test": "vitest"
  }
}`

	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		t.Fatalf("write package.json: %v", err)
	}

	info, err := parsePackageJSON(filePath)
	if err != nil {
		t.Fatalf("parsePackageJSON returned error: %v", err)
	}

	if info.PackageManager != "pnpm" {
		t.Fatalf("expected pnpm, got %s", info.PackageManager)
	}

	if len(info.Scripts) != 2 || info.Scripts[0] != "lint" || info.Scripts[1] != "test" {
		t.Fatalf("unexpected scripts: %#v", info.Scripts)
	}
}

func TestParsePyProject(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "pyproject.toml")
	if err := os.WriteFile(filePath, []byte("[tool.poetry]\nname = \"demo\"\n"), 0o644); err != nil {
		t.Fatalf("write pyproject.toml: %v", err)
	}

	info, err := parsePyProject(filePath)
	if err != nil {
		t.Fatalf("parsePyProject returned error: %v", err)
	}

	if info.Runner != "poetry run" {
		t.Fatalf("expected poetry run, got %q", info.Runner)
	}
}
