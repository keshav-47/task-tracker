package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/keshav-47/task_tracker/models"
)

func Load() ([]models.Task, error) {
	path := filepath.Join(".",models.FileName)

	_, err := os.Stat(path)
	if errors.Is(err,fs.ErrNotExist){
		if err := os.WriteFile(path, []byte("[]"), 0644); err != nil{
			return nil, fmt.Errorf("failed to create %s : %w",models.FileName,err)
		}
		return []models.Task{}, nil
	} else if err != nil {
		return nil, fmt.Errorf("stat %s: %w", models.FileName, err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", models.FileName, err)
	}

	if len(strings.TrimSpace(string(data))) == 0{
		return []models.Task{}, nil
	}

	var tasks []models.Task
	if err:= json.Unmarshal(data,&tasks); err != nil{
		return nil,fmt.Errorf("invalid JSON in %s: %w", models.FileName,err)
	}
	return tasks,nil
}

func Save(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "","  ")
	if err != nil {
		return fmt.Errorf("encode tasks: %w",err)
	}

	if err := os.WriteFile(models.FileName, data, 0644); err != nil {
		return  fmt.Errorf("write %s: %w", models.FileName, err)
	}
	 
	return nil
}

func NextId(tasks []models.Task) int {
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID{
			maxID = t.ID
		}
	}
	return maxID + 1 
}

func FindIndexById(tasks []models.Task, id int) int{
	for i, t := range tasks{
		if t.ID == id {
			return i
		}
	}
	return  -1 
}

func IsValidStatus(s string) bool {
	switch s {
	case models.StatusToDo, models.StatusInProgress, models.StatusDone :
		return  true

	default :
		return false
	}
}