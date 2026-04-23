package detect

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"gitassistant/internal/model"
)

type NodeInfo struct {
	PackageManager string
	Scripts        []string
}

type PythonInfo struct {
	Runner string
}

type RepoInfo struct {
	RootPath             string
	GitDir               string
	RuntimeOS            string
	DetectedProjectTypes []model.ProjectType
	Node                 NodeInfo
	Python               PythonInfo
}

type packageJSON struct {
	PackageManager string            `json:"packageManager"`
	Scripts        map[string]string `json:"scripts"`
}

func Inspect(path string) (RepoInfo, error) {
	rootPath, gitDir, err := resolveGitPaths(path)
	if err != nil {
		return RepoInfo{}, err
	}

	entries, err := os.ReadDir(rootPath)
	if err != nil {
		return RepoInfo{}, fmt.Errorf("read repository: %w", err)
	}

	info := RepoInfo{
		RootPath:  rootPath,
		GitDir:    gitDir,
		RuntimeOS: runtime.GOOS,
	}

	detected := map[model.ProjectType]bool{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		switch {
		case strings.HasSuffix(name, ".sln"), strings.HasSuffix(name, ".slnx"), strings.HasSuffix(name, ".csproj"):
			detected[model.ProjectDotNet] = true
		case name == "package.json":
			detected[model.ProjectNode] = true
			nodeInfo, parseErr := parsePackageJSON(filepath.Join(rootPath, name))
			if parseErr != nil {
				return RepoInfo{}, parseErr
			}
			info.Node = nodeInfo
		case name == "pyproject.toml":
			detected[model.ProjectPython] = true
			pythonInfo, parseErr := parsePyProject(filepath.Join(rootPath, name))
			if parseErr != nil {
				return RepoInfo{}, parseErr
			}
			info.Python = pythonInfo
		case name == "requirements.txt":
			detected[model.ProjectPython] = true
		}
	}

	info.DetectedProjectTypes = orderedProjectTypes(detected)
	return info, nil
}

func orderedProjectTypes(set map[model.ProjectType]bool) []model.ProjectType {
	order := []model.ProjectType{model.ProjectDotNet, model.ProjectNode, model.ProjectPython}
	var projectTypes []model.ProjectType
	for _, projectType := range order {
		if set[projectType] {
			projectTypes = append(projectTypes, projectType)
		}
	}
	return projectTypes
}

func resolveGitPaths(path string) (string, string, error) {
	rootCmd := exec.Command("git", "-C", path, "rev-parse", "--show-toplevel")
	rootOutput, err := rootCmd.Output()
	if err != nil {
		return "", "", errors.New("current directory is not inside a git repository")
	}

	gitDirCmd := exec.Command("git", "-C", path, "rev-parse", "--git-dir")
	gitDirOutput, err := gitDirCmd.Output()
	if err != nil {
		return "", "", errors.New("could not resolve .git directory")
	}

	rootPath := strings.TrimSpace(string(rootOutput))
	gitDir := strings.TrimSpace(string(gitDirOutput))
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(rootPath, gitDir)
	}

	return rootPath, filepath.Clean(gitDir), nil
}

func parsePackageJSON(path string) (NodeInfo, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return NodeInfo{}, fmt.Errorf("read package.json: %w", err)
	}

	var parsed packageJSON
	if err := json.Unmarshal(content, &parsed); err != nil {
		return NodeInfo{}, fmt.Errorf("parse package.json: %w", err)
	}

	var scripts []string
	for name := range parsed.Scripts {
		scripts = append(scripts, name)
	}
	sort.Strings(scripts)

	return NodeInfo{
		PackageManager: detectPackageManager(parsed.PackageManager),
		Scripts:        scripts,
	}, nil
}

func detectPackageManager(packageManagerField string) string {
	packageManagerField = strings.TrimSpace(strings.ToLower(packageManagerField))
	switch {
	case strings.HasPrefix(packageManagerField, "pnpm@"):
		return "pnpm"
	case strings.HasPrefix(packageManagerField, "yarn@"):
		return "yarn"
	case strings.HasPrefix(packageManagerField, "bun@"):
		return "bun"
	case strings.HasPrefix(packageManagerField, "npm@"):
		return "npm"
	default:
		return "npm"
	}
}

func parsePyProject(path string) (PythonInfo, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return PythonInfo{}, fmt.Errorf("read pyproject.toml: %w", err)
	}

	text := string(content)
	switch {
	case strings.Contains(text, "[tool.poetry]"):
		return PythonInfo{Runner: "poetry run"}, nil
	case strings.Contains(text, "[tool.pdm]"):
		return PythonInfo{Runner: "pdm run"}, nil
	case strings.Contains(text, "[tool.hatch]"):
		return PythonInfo{Runner: "hatch run"}, nil
	default:
		return PythonInfo{}, nil
	}
}

func ScriptCommand(packageManager, script string) string {
	switch packageManager {
	case "yarn", "pnpm", "bun":
		return fmt.Sprintf("%s %s", packageManager, script)
	default:
		return fmt.Sprintf("npm run %s", script)
	}
}

func PrefixCommand(prefix, command string) string {
	if prefix == "" {
		return command
	}
	return prefix + " " + command
}
