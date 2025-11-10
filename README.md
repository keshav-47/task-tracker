Ah, I see what’s happening 👀 — in your screenshot, the README text is getting split into multiple code blocks (instead of one continuous section) because Markdown interprets nested triple backticks (```bash) as starting and ending new blocks.

To make it one single block of text (so you can copy-paste easily into VS Code or GitHub without broken sections), here’s the entire README as plain text — no nested Markdown code fences that break rendering.

Just copy this whole thing into your README.md file ⤵️

🧩 Task Tracker CLI (Go)

A simple command-line tool to track and manage your tasks — built with pure Go (no external dependencies).
You can add, update, delete, and mark tasks as todo, in-progress, or done, all from your terminal.

🚀 Features

Add, update, and delete tasks

Mark tasks as in-progress or done

List tasks by status or view all

Stores data locally in tasks.json (auto-created)

Built with the Go standard library — no third-party packages

🧱 Tech Stack

Language: Go (Golang)

Storage: JSON file (local filesystem)

Interface: Command Line Interface (CLI)

📦 Installation
1️⃣ Clone this repository
git clone https://github.com/keshav-47/task_tracker.git
cd task_tracker

2️⃣ Build the executable
go build -o task-cli

3️⃣ Run the CLI
./task-cli help

🧰 Usage Examples
➕ Add a new task
./task-cli add "Buy groceries"
# Output: Task added successfully (ID: 1)

✏️ Update an existing task
./task-cli update 1 "Buy groceries and cook dinner"
# Output: Updated task #1

❌ Delete a task
./task-cli delete 1
# Output: Deleted task #1: Buy groceries and cook dinner

🚧 Mark a task as in-progress
./task-cli mark-in-progress 1
# Output: Task #1 marked as in-progress

✅ Mark a task as done
./task-cli mark-done 1
# Output: Task #1 marked as done

📋 List all tasks
./task-cli list

📂 List tasks by status
./task-cli list todo
./task-cli list in-progress
./task-cli list done

🧩 Task Properties

Each task is stored in tasks.json with the following structure:

{
  "id": 1,
  "description": "Buy groceries",
  "status": "in-progress",
  "createdAt": "2025-11-11T10:24:00+05:30",
  "updatedAt": "2025-11-11T11:00:00+05:30"
}

🧠 Status Definitions
Status	    Meaning
todo	      Task not yet started
in-progress	Currently being worked on
done	      Task completed

💡 Future Improvements

Add due dates and priorities

Support search and filtering

Export tasks as CSV

Add undo/redo functionality

Integrate with a REST API backend (optional)

🧑‍💻 Author

Keshav Mittal
GitHub: keshav-47

LinkedIn: linkedin.com/in/keshav-mittal-47

🪪 License

This project is licensed under the MIT License — feel free to use and modify it.
