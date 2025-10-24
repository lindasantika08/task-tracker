package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

const fileName = "tasks.json"

// Load tasks from file
func loadTasks() ([]Task, error) {
	file, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(file, &tasks)
	return tasks, err
}

// Save tasks to file
func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, data, 0644)
}

// Find index of task by ID
func findTaskIndex(tasks []Task, id int) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: task-cli [add|update|delete|list|mark-in-progress|mark-done]")
		return
	}

	command := os.Args[1]
	tasks, _ := loadTasks()

	switch command {

	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task description")
			return
		}
		desc := os.Args[2]
		id := len(tasks) + 1
		task := Task{
			ID:          id,
			Description: desc,
			Status:      "todo",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		tasks = append(tasks, task)
		saveTasks(tasks)
		fmt.Printf("Task added successfully (ID: %d)\n", id)

	case "update":
		if len(os.Args) < 4 {
			fmt.Println("Usage: task-cli update <id> <new description>")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		newDesc := os.Args[3]
		i := findTaskIndex(tasks, id)
		if i == -1 {
			fmt.Println("Task not found")
			return
		}
		tasks[i].Description = newDesc
		tasks[i].UpdatedAt = time.Now()
		saveTasks(tasks)
		fmt.Println("Task updated successfully")

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: task-cli delete <id>")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		i := findTaskIndex(tasks, id)
		if i == -1 {
			fmt.Println("Task not found")
			return
		}
		tasks = append(tasks[:i], tasks[i+1:]...)
		saveTasks(tasks)
		fmt.Println("Task deleted successfully")

	case "mark-in-progress":
		id, _ := strconv.Atoi(os.Args[2])
		i := findTaskIndex(tasks, id)
		if i == -1 {
			fmt.Println("Task not found")
			return
		}
		tasks[i].Status = "in-progress"
		tasks[i].UpdatedAt = time.Now()
		saveTasks(tasks)
		fmt.Println("Task marked as in-progress")

	case "mark-done":
		id, _ := strconv.Atoi(os.Args[2])
		i := findTaskIndex(tasks, id)
		if i == -1 {
			fmt.Println("Task not found")
			return
		}
		tasks[i].Status = "done"
		tasks[i].UpdatedAt = time.Now()
		saveTasks(tasks)
		fmt.Println("Task marked as done")

	case "list":
		if len(os.Args) == 2 {
			for _, t := range tasks {
				fmt.Printf("[%d] %s - %s\n", t.ID, t.Description, t.Status)
			}
			return
		}
		filter := os.Args[2]
		for _, t := range tasks {
			if t.Status == filter {
				fmt.Printf("[%d] %s - %s\n", t.ID, t.Description, t.Status)
			}
		}

	default:
		fmt.Println("Unknown command")
	}
}
