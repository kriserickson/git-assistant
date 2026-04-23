package app

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"

	"gitassistant/internal/detect"
	"gitassistant/internal/hooks"
	"gitassistant/internal/model"
	"gitassistant/internal/templates"
)

func Run() error {
	currentDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("resolve current directory: %w", err)
	}

	repoInfo, err := detect.Inspect(currentDir)
	if err != nil {
		return err
	}

	projectType, err := promptProjectType(repoInfo)
	if err != nil {
		return err
	}

	store, err := templates.NewStore()
	if err != nil {
		return err
	}

	selection, err := chooseTasks(store, repoInfo, projectType)
	if err != nil {
		return err
	}
	if len(selection.Tasks) == 0 {
		return errors.New("at least one task must be selected")
	}

	generated, err := hooks.Generate(hooks.Plan{
		Hooks: selection.Hooks,
		Tasks: selection.Tasks,
	})
	if err != nil {
		return err
	}

	fmt.Println("Validating the generated hook script...")
	if err := hooks.Validate(repoInfo.RootPath, generated.Validation); err != nil {
		return err
	}

	backupPlan, err := hooks.PrepareBackup(repoInfo.GitDir, generated)
	if err != nil {
		return err
	}

	if warning := hooks.FormatBackupWarning(backupPlan); warning != "" {
		var confirm bool
		if err := survey.AskOne(&survey.Confirm{
			Message: warning,
			Default: false,
		}, &confirm); err != nil {
			return err
		}
		if !confirm {
			return errors.New("installation cancelled")
		}
	}

	if err := hooks.Install(repoInfo.GitDir, generated, backupPlan); err != nil {
		return err
	}

	fmt.Printf("Installed %s in %s\n", formatHookTypes(selection.Hooks), repoInfo.RootPath)
	return nil
}

type taskSelection struct {
	Tasks []model.Task
	Hooks []model.HookType
}

func promptProjectType(repoInfo detect.RepoInfo) (model.ProjectType, error) {
	type option struct {
		Label string
		Value model.ProjectType
	}

	detected := map[model.ProjectType]bool{}
	for _, projectType := range repoInfo.DetectedProjectTypes {
		detected[projectType] = true
	}

	projectOrder := append([]model.ProjectType{}, repoInfo.DetectedProjectTypes...)
	for _, fallback := range []model.ProjectType{model.ProjectDotNet, model.ProjectNode, model.ProjectPython} {
		if !detected[fallback] {
			projectOrder = append(projectOrder, fallback)
		}
	}

	var options []option
	for _, projectType := range projectOrder {
		label := projectType.DisplayName()
		if detected[projectType] {
			label += " (detected)"
		}
		options = append(options, option{Label: label, Value: projectType})
	}

	choices := make([]string, 0, len(options))
	for _, opt := range options {
		choices = append(choices, opt.Label)
	}

	var selected string
	if err := survey.AskOne(&survey.Select{
		Message: "Choose the project type for this hook:",
		Options: choices,
		Default: choices[0],
	}, &selected); err != nil {
		return "", err
	}

	for _, opt := range options {
		if opt.Label == selected {
			return opt.Value, nil
		}
	}

	return "", errors.New("invalid project type selection")
}

func chooseTasks(store *templates.Store, repoInfo detect.RepoInfo, projectType model.ProjectType) (taskSelection, error) {
	savedTemplates, err := store.List(projectType)
	if err != nil {
		return taskSelection{}, err
	}

	useTemplate := false
	if len(savedTemplates) > 0 {
		if err := survey.AskOne(&survey.Confirm{
			Message: fmt.Sprintf("Use a saved %s task template?", projectType.DisplayName()),
			Default: true,
		}, &useTemplate); err != nil {
			return taskSelection{}, err
		}
	}

	if useTemplate {
		return promptTemplateSelection(savedTemplates)
	}

	tasks, err := promptProjectTasks(projectType, repoInfo)
	if err != nil {
		return taskSelection{}, err
	}
	if len(tasks) == 0 {
		return taskSelection{Tasks: tasks}, nil
	}

	hookTypes, err := promptHookTypes()
	if err != nil {
		return taskSelection{}, err
	}

	var saveTemplate bool
	if err := survey.AskOne(&survey.Confirm{
		Message: "Save these tasks as a reusable template?",
		Default: true,
	}, &saveTemplate); err != nil {
		return taskSelection{}, err
	}

	if saveTemplate {
		var name string
		if err := survey.AskOne(&survey.Input{
			Message: "Template name:",
			Default: fmt.Sprintf("%s %s", projectType.DisplayName(), strings.ToLower(tasks[0].Name)),
		}, &name, survey.WithValidator(survey.Required)); err != nil {
			return taskSelection{}, err
		}

		if err := store.Save(model.TaskTemplate{
			Name:        name,
			ProjectType: projectType,
			Hooks:       hookTypes,
			Tasks:       tasks,
		}); err != nil {
			return taskSelection{}, err
		}
	}

	return taskSelection{Tasks: tasks, Hooks: hookTypes}, nil
}

func promptTemplateSelection(savedTemplates []model.TaskTemplate) (taskSelection, error) {
	options := make([]string, 0, len(savedTemplates))
	templateByName := map[string]model.TaskTemplate{}
	for _, template := range savedTemplates {
		var commandNames []string
		for _, task := range template.Tasks {
			commandNames = append(commandNames, task.Command)
		}
		hookSummary := "choose hook(s) at install"
		if hooks, err := model.NormalizeHookTypes(template.Hooks); err == nil && len(hooks) > 0 {
			hookSummary = formatHookTypes(hooks)
		}
		label := fmt.Sprintf("%s [%s | %s]", template.Name, hookSummary, strings.Join(commandNames, ", "))
		options = append(options, label)
		templateByName[label] = template
	}

	var selected string
	if err := survey.AskOne(&survey.Select{
		Message: "Choose a saved task template:",
		Options: options,
		Default: options[0],
	}, &selected); err != nil {
		return taskSelection{}, err
	}

	template, ok := templateByName[selected]
	if !ok {
		return taskSelection{}, errors.New("invalid template selection")
	}

	hookTypes, err := model.NormalizeHookTypes(template.Hooks)
	if err != nil {
		return taskSelection{}, fmt.Errorf("template %q has invalid hooks: %w", template.Name, err)
	}
	if len(hookTypes) == 0 {
		hookTypes, err = promptHookTypes()
		if err != nil {
			return taskSelection{}, err
		}
	}

	return taskSelection{Tasks: template.Tasks, Hooks: hookTypes}, nil
}

func promptProjectTasks(projectType model.ProjectType, repoInfo detect.RepoInfo) ([]model.Task, error) {
	predefined := predefinedTasks(projectType, repoInfo)
	choices := make([]string, 0, len(predefined))
	taskByName := map[string]model.Task{}
	for _, task := range predefined {
		label := fmt.Sprintf("%s (%s)", task.Name, task.Command)
		choices = append(choices, label)
		taskByName[label] = task
	}

	var selected []string
	if len(choices) > 0 {
		if err := survey.AskOne(&survey.MultiSelect{
			Message: "Select the commands to run in this hook:",
			Options: choices,
		}, &selected); err != nil {
			return nil, err
		}
	}

	var tasks []model.Task
	for _, choice := range selected {
		tasks = append(tasks, taskByName[choice])
	}

	for {
		var addCustom bool
		if err := survey.AskOne(&survey.Confirm{
			Message: "Add another custom command?",
			Default: len(tasks) == 0,
		}, &addCustom); err != nil {
			return nil, err
		}

		if !addCustom {
			break
		}

		var command string
		if err := survey.AskOne(&survey.Input{
			Message: "Custom command:",
		}, &command, survey.WithValidator(survey.Required)); err != nil {
			return nil, err
		}

		tasks = append(tasks, model.Task{
			Name:    "Custom command",
			Command: strings.TrimSpace(command),
		})
	}

	return tasks, nil
}

func promptHookTypes() ([]model.HookType, error) {
	allHooks := model.AllHookTypes()
	options := make([]string, 0, len(allHooks))
	for _, hook := range allHooks {
		options = append(options, string(hook))
	}

	var selected []string
	if err := survey.AskOne(&survey.MultiSelect{
		Message: "Which hooks do you want to add?",
		Options: options,
		Default: []string{options[0]},
	}, &selected); err != nil {
		return nil, err
	}

	hookTypes := make([]model.HookType, 0, len(selected))
	for _, hook := range selected {
		hookTypes = append(hookTypes, model.HookType(hook))
	}

	hookTypes, err := model.NormalizeHookTypes(hookTypes)
	if err != nil {
		return nil, err
	}
	if len(hookTypes) == 0 {
		return nil, errors.New("at least one hook must be selected")
	}

	return hookTypes, nil
}

func formatHookTypes(hooks []model.HookType) string {
	names := make([]string, 0, len(hooks))
	for _, hook := range hooks {
		names = append(names, string(hook))
	}
	return strings.Join(names, ", ")
}

func predefinedTasks(projectType model.ProjectType, repoInfo detect.RepoInfo) []model.Task {
	switch projectType {
	case model.ProjectDotNet:
		return []model.Task{
			{Name: "dotnet test", Command: "dotnet test"},
			{Name: "dotnet format", Command: "dotnet format"},
			{Name: "dotnet csharpier format", Command: "dotnet csharpier format ."},
		}
	case model.ProjectNode:
		var tasks []model.Task
		for _, script := range repoInfo.Node.Scripts {
			command := detect.ScriptCommand(repoInfo.Node.PackageManager, script)
			tasks = append(tasks, model.Task{
				Name:    script,
				Command: command,
			})
		}
		return tasks
	case model.ProjectPython:
		baseTasks := []string{"pytest", "ruff check .", "black --check .", "mypy ."}
		tasks := make([]model.Task, 0, len(baseTasks))
		for _, command := range baseTasks {
			tasks = append(tasks, model.Task{
				Name:    command,
				Command: detect.PrefixCommand(repoInfo.Python.Runner, command),
			})
		}
		return tasks
	default:
		return nil
	}
}
