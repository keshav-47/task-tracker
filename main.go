package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/keshav-47/task_tracker/core"
	"github.com/keshav-47/task_tracker/models"
	"github.com/keshav-47/task_tracker/repository"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmd := strings.ToLower(os.Args[1])

	switch cmd {
	case "add":
		requireArgs(3,"add <description>")
		desc := strings.TrimSpace(strings.Join(os.Args[2:], " "))
		must(core.AddTask(desc))

	case "update":
		requireArgs(4, "update <id> <new-description>")
		id := mustParseID(os.Args[2])
		desc:= strings.TrimSpace(strings.Join(os.Args[3:], " "))
		must(core.UpdateTask(id,desc))

	case "delete":
		requireArgs(3, "delete <id>")
		id := mustParseID(os.Args[2])
		must(core.DeleteTask(id))

	case "mark-in-progress":
		requireArgs(3, "mark-in-progress <id>")
		id := mustParseID(os.Args[2])
		must(core.SetStatus(id,models.StatusInProgress))
	
	case "mark-done":
		requireArgs(3, "mark-done <id>")
		id := mustParseID(os.Args[2])
		must(core.SetStatus(id,models.StatusDone))

	case "mark-todo":
		requireArgs(3, "mark-todo <id>")
		id := mustParseID(os.Args[2])
		must(core.SetStatus(id,models.StatusToDo))

	case "list":
		status := ""
		if len(os.Args) >= 3 {
			status = strings.ToLower(os.Args[2])
			if status != "" && !repository.IsValidStatus(status){
				fatal(fmt.Errorf("invalid status %q; use: todo | in-progress | done", status))
			}
		}
		must(core.ListTasks(status))
	
	case "help", "-h", "--help":
		printHelp()
	
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		printHelp()

	}


}


func printHelp() {
  fmt.Println(`Task Tracker CLI (Go, no dependencies)

Usage:
  task-cli add <description>
  task-cli update <id> <new-description>
  task-cli delete <id>
  task-cli mark-in-progress <id>
  task-cli mark-done <id>
  task-cli mark-todo <id>        # optional convenience
  task-cli list [status]         # status: todo | in-progress | done
  task-cli help

Notes:
  • Tasks stored in ./tasks.json (auto-created).
  • Timestamps are RFC3339 (local time).`)
}

func requireArgs(n int, usage string) {
	if len(os.Args) < n {
		fatal(fmt.Errorf("missing arguments; usage: %s", usage))
	}
}

func must(err error) {
	if err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}

func mustParseID(s string) int {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		fatal(fmt.Errorf("invalid id %q; must be a positive integer", s))
	}
	return id
}