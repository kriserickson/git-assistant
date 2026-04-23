package hooks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type BackupPlan struct {
	ExistingPaths []string
	BackupPaths   map[string]string
}

func PrepareBackup(gitDir string, generated GeneratedHook) (BackupPlan, error) {
	backupPlan := BackupPlan{
		BackupPaths: map[string]string{},
	}

	timestamp := time.Now().Format("20060102-150405")
	for _, fileName := range generated.ManagedFileNames {
		targetPath := filepath.Join(gitDir, "hooks", fileName)
		if _, err := os.Stat(targetPath); err == nil {
			backupPlan.ExistingPaths = append(backupPlan.ExistingPaths, targetPath)
			backupPlan.BackupPaths[targetPath] = targetPath + ".bak." + timestamp
		} else if !os.IsNotExist(err) {
			return BackupPlan{}, fmt.Errorf("check existing hook file %s: %w", targetPath, err)
		}
	}

	return backupPlan, nil
}

func Install(gitDir string, generated GeneratedHook, backupPlan BackupPlan) error {
	hooksDir := filepath.Join(gitDir, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return fmt.Errorf("create hooks directory: %w", err)
	}

	var movedBackups []string
	for _, existingPath := range backupPlan.ExistingPaths {
		backupPath := backupPlan.BackupPaths[existingPath]
		if err := os.Rename(existingPath, backupPath); err != nil {
			return fmt.Errorf("backup existing hook %s: %w", existingPath, err)
		}
		movedBackups = append(movedBackups, existingPath)
	}

	var writtenPaths []string
	for _, file := range generated.InstallFiles {
		targetPath := filepath.Join(hooksDir, file.Name)
		if err := os.WriteFile(targetPath, []byte(file.Content), file.Mode); err != nil {
			restoreInstall(backupPlan, movedBackups, writtenPaths)
			return fmt.Errorf("write hook file %s: %w", targetPath, err)
		}

		if err := os.Chmod(targetPath, file.Mode); err != nil {
			restoreInstall(backupPlan, movedBackups, writtenPaths)
			return fmt.Errorf("set permissions on %s: %w", targetPath, err)
		}

		writtenPaths = append(writtenPaths, targetPath)
	}

	return nil
}

func restoreInstall(backupPlan BackupPlan, movedBackups, writtenPaths []string) {
	for _, path := range writtenPaths {
		_ = os.Remove(path)
	}

	for _, originalPath := range movedBackups {
		backupPath := backupPlan.BackupPaths[originalPath]
		_ = os.Rename(backupPath, originalPath)
	}
}

func Validate(repoPath string, validation ValidationSpec) error {
	tempDir, err := os.MkdirTemp("", "gitassistant-hook-*")
	if err != nil {
		return fmt.Errorf("create validation directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	scriptPath := filepath.Join(tempDir, validation.FileName)
	if err := os.WriteFile(scriptPath, []byte(validation.Content), 0o755); err != nil {
		return fmt.Errorf("write validation script: %w", err)
	}

	command, err := resolveValidationCommand(validation.Command)
	if err != nil {
		return err
	}
	command = append(command, scriptPath)

	cmd := exec.Command(command[0], command[1:]...)
	cmd.Dir = repoPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = append(os.Environ(), "GITASSISTANT_REPO_ROOT="+repoPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run validation script: %w", err)
	}

	return nil
}

func resolveValidationCommand(command []string) ([]string, error) {
	if len(command) == 0 {
		return nil, fmt.Errorf("validation command is not configured")
	}

	resolvedPath, err := resolveExecutable(command[0])
	if err != nil {
		return nil, err
	}

	return append([]string{resolvedPath}, command[1:]...), nil
}

func resolveExecutable(name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}

	if runtime.GOOS == "windows" && strings.EqualFold(name, "sh") {
		return resolveWindowsShell()
	}

	return "", fmt.Errorf("locate %s in PATH", name)
}

func resolveWindowsShell() (string, error) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		return "", fmt.Errorf("locate git for shell validation: %w", err)
	}

	gitDir := filepath.Dir(gitPath)
	candidates := []string{
		filepath.Join(gitDir, "sh.exe"),
		filepath.Join(gitDir, "..", "bin", "sh.exe"),
		filepath.Join(gitDir, "..", "usr", "bin", "sh.exe"),
	}

	for _, candidate := range candidates {
		candidate = filepath.Clean(candidate)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("could not locate sh.exe relative to git at %s", gitPath)
}

func FormatBackupWarning(backupPlan BackupPlan) string {
	if len(backupPlan.ExistingPaths) == 0 {
		return ""
	}

	var builder strings.Builder
	builder.WriteString("Existing hook files were found and will be backed up before replacement:\n")
	for _, existingPath := range backupPlan.ExistingPaths {
		builder.WriteString(" - ")
		builder.WriteString(existingPath)
		builder.WriteString(" -> ")
		builder.WriteString(backupPlan.BackupPaths[existingPath])
		builder.WriteString("\n")
	}
	builder.WriteString("Continue?")
	return builder.String()
}
