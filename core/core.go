package core

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/keshav-47/task_tracker/models"
	"github.com/keshav-47/task_tracker/repository"
)

func nowRFC3339() string {
	return time.Now().Format(time.RFC3339)
}

func trimRFC3339(ts string) string {
	if ts == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ts
	}
	return t.Format("2006-01-02 15:04:05")
}

func AddTask(description string) error {
	if strings.TrimSpace(description) == ""{
		return errors.New("desciption cannot be empty")
	} 

	tasks, err := repository.Load()

	if err != nil {
		return err
	}

	id  := repository.NextId(tasks)
	now := nowRFC3339()

	task := models.Task{
		ID:          id,
		Description: description,
		Status:      models.StatusToDo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tasks = append (tasks,task)
	if err := repository.Save(tasks); err != nil {
		return err 
	}

	fmt.Printf("Task added Successfully (ID: %d)\n", id)

	return nil
}

func UpdateTask(id int, newDesc string) error {
	if strings.TrimSpace(newDesc) == ""{
		return  errors.New("new Desciption cannot be empty")	
	}

	tasks, err := repository.Load()
	if err != nil {
		return err
	}

	index := repository.FindIndexById(tasks,id)

	if index < 0 {
		return  fmt.Errorf("task #%d not found", id)
	}

	t := tasks[index]

	t.Description = newDesc
	t.UpdatedAt = nowRFC3339()
	tasks[index] = t

	if err := repository.Save(tasks); err != nil {
		return err
	}

	fmt.Printf("Updated Task #%d\n", id)
	return  nil 
}

func DeleteTask(id int) error {
	tasks, err := repository.Load()

	if err != nil {
		return  err
	}

	index := repository.FindIndexById(tasks, id)

	if index < 0 {
		return fmt.Errorf("task #%d not found", id)
	}

	desc:= tasks[index].Description
	tasks = append(tasks[:index], tasks[index+1:]...)

	if err := repository.Save(tasks); err != nil {
		return err
	}

	fmt.Printf("Deleted tasl #%d: %s\n", id, desc)
	return nil
}

func SetStatus(id int, status string) error {
	if !repository.IsValidStatus(status){
		return  fmt.Errorf("invalid status %q; use : todo | in-progress | done", status)
	}

	tasks, err := repository.Load()

	if err != nil {
		return nil 
	}

	index := repository.FindIndexById(tasks,id)

	if index < 0 {
		return fmt.Errorf("task #%d not found", id)
	}

	t := tasks[index]

	t.Status = status
	t.UpdatedAt = nowRFC3339()
	tasks[index] = t

	if err := repository.Save(tasks); err != nil {
		return err 
	}

	switch status {
	case models.StatusInProgress :
		fmt.Printf("Task #%d marked as in-progress\n", id)

	case models.StatusDone :
		fmt.Printf("Task #%d marked as done\n", id)

	case models.StatusToDo :
		fmt.Printf("Task #%d marked as todo\n", id)
	}

	return nil 
}

func ListTasks(filter string) error {
	tasks, err := repository.Load()

	if err != nil {
		return err
	}

	filtered := tasks[:0]

	if filter == "" {
		filtered = tasks
	} else {
		for _, t := range tasks {
			if t.Status == filter{
				filtered = append(filtered, t)
			}
		}
	}

	sort.Slice(filtered, func(i, j int) bool {return filtered[i].ID < filtered[j].ID})

	if len(filtered) == 0 {
		if filter == ""{
			fmt.Println("No Tasks Found.")
		} else {
			fmt.Printf("No tasks with status #%q.\n", filter)
		}
		return nil
	}

	fmt.Printf("%-4s  %-12s  %-19s  %-19s  %s\n", "ID", "STATUS", "CREATED AT", "UPDATED AT", "DESCRIPTION")
	fmt.Printf("%-4s  %-12s  %-19s  %-19s  %s\n", strings.Repeat("-", 4), strings.Repeat("-", 12), strings.Repeat("-", 19), strings.Repeat("-", 19), strings.Repeat("-", 40))

	for _, t := range filtered {
		created := trimRFC3339(t.CreatedAt)
		updated := trimRFC3339(t.UpdatedAt)
		fmt.Printf("%-4d  %-12s  %-19s  %-19s  %s\n", t.ID, t.Status, created, updated, t.Description)
	}

	return nil
}
