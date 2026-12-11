package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usage = `Usage: task-tracker-cli <command>

Commands:
  add <title>  Add a task
  list         List all tasks
  done <id>    Mark a task complete
  help         Show this help
`

func main() {
	store := taskStore{path: "tasks.json"}
	if err := run(os.Args[1:], os.Stdout, store); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer, store taskStore) error {
	if len(args) == 0 {
		_, err := io.WriteString(out, usage)
		return err
	}
	switch args[0] {
	case "add":
		return addTask(out, store, strings.TrimSpace(strings.Join(args[1:], " ")))
	case "list":
		if len(args) != 1 {
			return fmt.Errorf("usage: task-tracker-cli list")
		}
		return listTasks(out, store)
	case "done":
		if len(args) != 2 {
			return fmt.Errorf("usage: task-tracker-cli done <id>")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil || id < 1 {
			return fmt.Errorf("task ID must be a positive integer")
		}
		return completeTask(out, store, id)
	case "help", "-h", "--help":
		_, err := io.WriteString(out, usage)
		return err
	default:
		return fmt.Errorf("unknown command %q; run task-tracker-cli help", args[0])
	}
}

func addTask(out io.Writer, store taskStore, title string) error {
	if title == "" {
		return fmt.Errorf("usage: task-tracker-cli add <title>")
	}
	newTask := task{Title: title}
	err := store.update(func(tasks []task) ([]task, error) {
		maxID := 0
		for _, existing := range tasks {
			maxID = max(maxID, existing.ID)
		}
		newTask.ID = maxID + 1
		if newTask.ID < 1 {
			return nil, fmt.Errorf("no task IDs remain")
		}
		return append(tasks, newTask), nil
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Added task %d: %s\n", newTask.ID, newTask.Title)
	return err
}

func listTasks(out io.Writer, store taskStore) error {
	tasks, err := store.load()
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		_, err := fmt.Fprintln(out, "No tasks yet.")
		return err
	}
	for _, task := range tasks {
		mark := " "
		if task.Done {
			mark = "x"
		}
		if _, err := fmt.Fprintf(out, "[%s] %d  %s\n", mark, task.ID, task.Title); err != nil {
			return err
		}
	}
	return nil
}

func completeTask(out io.Writer, store taskStore, id int) error {
	err := store.update(func(tasks []task) ([]task, error) {
		for i := range tasks {
			if tasks[i].ID == id {
				tasks[i].Done = true
				return tasks, nil
			}
		}
		return nil, fmt.Errorf("task %d was not found", id)
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Completed task %d.\n", id)
	return err
}
