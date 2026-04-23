package templates

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gitassistant/internal/model"
)

type Store struct {
	dir string
}

func NewStore() (*Store, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user config directory: %w", err)
	}

	dir := filepath.Join(configDir, "gitassistant", "templates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create template directory: %w", err)
	}

	return &Store{dir: dir}, nil
}

func (s *Store) List(projectType model.ProjectType) ([]model.TaskTemplate, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("read template directory: %w", err)
	}

	var templates []model.TaskTemplate
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		content, err := os.ReadFile(filepath.Join(s.dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read template %s: %w", entry.Name(), err)
		}

		var template model.TaskTemplate
		if err := json.Unmarshal(content, &template); err != nil {
			return nil, fmt.Errorf("parse template %s: %w", entry.Name(), err)
		}

		if template.ProjectType == projectType {
			templates = append(templates, template)
		}
	}

	sort.Slice(templates, func(i, j int) bool {
		return strings.ToLower(templates[i].Name) < strings.ToLower(templates[j].Name)
	})

	return templates, nil
}

func (s *Store) Save(template model.TaskTemplate) error {
	filePath := filepath.Join(s.dir, sanitizeFileName(template.Name)+".json")
	content, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return fmt.Errorf("serialize template: %w", err)
	}

	if err := os.WriteFile(filePath, append(content, '\n'), 0o644); err != nil {
		return fmt.Errorf("write template: %w", err)
	}

	return nil
}

var invalidFileNameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	name = invalidFileNameChars.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-.")
	if name == "" {
		return "template"
	}
	return strings.ToLower(name)
}
