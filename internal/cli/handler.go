package cli

import (
	"errors"
	"fmt"
	"go-todo-cli/internal/todo"
	"strconv"
)

func Run(args []string) error {
	if len(args) < 2 {
		return errors.New("expected 'add', 'list', 'done', or 'delete'")
	}

	repo := todo.NewRepository(".todo.json")
	service := todo.NewService(repo)
	fmt.Println(args)
	switch args[1] {
	case "add":
		if len(args) < 3 {
			return errors.New("missing task title")
		}
		title := args[2]
		return service.AddTask(title)

	case "list":
		tasks, err := service.ListTasks()
		if err != nil {
			return err
		}
		for _, t := range tasks {
			status := " "
			if t.Completed {
				status = "✔"
			}
			fmt.Printf("%d. [%s] %s (created %s)\n",
				t.ID, status, t.Title, t.CreatedAt.Format("2006-01-02 15:04"))
		}
		return nil

	case "done":
		if len(args) < 3 {
			return errors.New("missing task id")
		}
		id, err := strconv.Atoi(args[2])
		if err != nil {
			return errors.New("invalid task id")
		}
		return service.CompleteTask(id)

	case "delete":
		if len(args) < 3 {
			return errors.New("missing task id")
		}
		id, err := strconv.Atoi(args[2])
		if err != nil {
			return errors.New("invalid task id")
		}
		return service.DeleteTask(id)

	default:
		return errors.New("unknown command")
	}
}
