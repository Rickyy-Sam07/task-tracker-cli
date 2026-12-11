# Task Tracker CLI

Add tasks, see what is left to do, and mark tasks complete from PowerShell.

## Run the project

Install Go 1.23 or newer and open PowerShell in this project folder.

```powershell
go run . add "Read a chapter"
go run . add "Buy groceries"
go run . list
go run . done 1
go run . list
```

`list` shows each task's ID and uses `[ ]` for open tasks and `[x]` for completed tasks. With a fresh task file, the final command produces the following output.

```text
[x] 1  Read a chapter
[ ] 2  Buy groceries
```

Use `go run . help` to see all commands.

## Build and test

```powershell
go test ./...
go build -o task-tracker-cli.exe .
.\task-tracker-cli.exe list
```

The CLI saves tasks in `tasks.json` in the directory where you run it. Run it from the same directory to keep working with the same list. The task file is ignored by Git.

While an add or completion is in progress, another write reports that the task file is locked. Retry once the first command finishes. If an interrupted process leaves `tasks.json.lock` behind, remove that file after confirming no task command is still writing.

## How the code fits together

- `main.go` reads command-line arguments, validates inputs, and prints results.
- `store.go` loads the JSON file and saves updates through a temporary file. An exclusive lock prevents two commands from writing over each other's changes.
- `main_test.go` checks the task lifecycle, preservation of malformed input, and behavior when a write is already in progress.
