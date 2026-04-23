# GitAssistant

GitAssistant is a small interactive CLI for generating Git hooks from common project commands. It detects the project type in the current repository, lets you pick commands to run, validates the generated script, backs up any existing hook, and installs the hook files for you.

## Features

- Detects `.NET`, Node, and Python repositories from the current Git repo root
- Offers built-in task suggestions for supported project types
- Supports custom commands in addition to predefined tasks
- Installs `pre-commit`, `pre-push`, or both at the same time
- Saves reusable task templates, including the selected hook set
- Backs up existing hook files before replacing them

## Supported defaults

| Project type | Default commands |
| --- | --- |
| .NET | `dotnet test`, `dotnet format`, `dotnet csharpier format .` |
| Node | Package scripts from `package.json` |
| Python | `pytest`, `ruff check .`, `black --check .`, `mypy .` |

Python commands are prefixed automatically when `pyproject.toml` indicates Poetry, PDM, or Hatch.

## Usage

Run the binary from anywhere inside a Git repository:

```bash
gitassistant
```

The CLI will:

1. Detect the repository root and project type.
2. Let you choose built-in and custom commands.
3. Let you choose `pre-commit`, `pre-push`, or both.
4. Validate the generated shell hook.
5. Back up and install the hook files in `.git\hooks`.

## Templates

Saved templates are stored in the user config directory under:

```text
gitassistant/templates
```

Templates are scoped by project type and include both the selected commands and hook names.

## Build

```bash
go build ./...
```

To produce the Windows executable in the repository root:

```bash
go build -o gitassistant.exe .
```

## Requirements

- Go 1.22+
- Git available on `PATH`
- Any tools referenced by the selected hook commands available in the target repository environment

## License

MIT. See `LICENSE`.
