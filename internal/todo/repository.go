package todo

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Repository struct {
	file string
}

func NewRepository(filename string) *Repository {
	home, _ := os.UserHomeDir()
	return &Repository{file: filepath.Join(home, filename)}
}

func (r *Repository) Load() ([]Task, error) {
	if _, err := os.Stat(r.file); errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil
	}

	data, err := os.ReadFile(r.file)
	if err != nil {
		return nil, err
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *Repository) Save(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.file, data, 0644)
}
