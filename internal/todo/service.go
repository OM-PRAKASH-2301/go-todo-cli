package todo

import (
	"errors"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) AddTask(title string) error {
	tasks, err := s.repo.Load()
	if err != nil {
		return err
	}

	newTask := Task{
		ID:        len(tasks) + 1,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
	}

	tasks = append(tasks, newTask)
	return s.repo.Save(tasks)
}

func (s *Service) ListTasks() ([]Task, error) {
	return s.repo.Load()
}

func (s *Service) CompleteTask(id int) error {
	tasks, err := s.repo.Load()
	if err != nil {
		return err
	}

	found := false
	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Completed = true
			found = true
			break
		}
	}

	if !found {
		return errors.New("task not found")
	}

	return s.repo.Save(tasks)
}

func (s *Service) DeleteTask(id int) error {
	tasks, err := s.repo.Load()
	if err != nil {
		return err
	}

	newTasks := []Task{}
	found := false
	for _, task := range tasks {
		if task.ID == id {
			found = true
			continue
		}
		newTasks = append(newTasks, task)
	}

	if !found {
		return errors.New("task not found")
	}

	return s.repo.Save(newTasks)
}
