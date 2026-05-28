package main

import (
	"fmt"
	"time"
)

func AddTask(desc string) {
	tasks, _ := LoadTasks()

	newID := 1
	if len(tasks) > 0 {
		newID = tasks[len(tasks)-1].ID + 1
	}

	newTask := Task{
		ID:          newID,
		Description: desc,
		Status:      StatusTodo,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	tasks = append(tasks, newTask)
	SaveTasks(tasks)
	fmt.Printf("Task added successfully (ID: %d)\n", newID)
}

func UpdateTask(id int, newDesc string) {
	tasks, _ := LoadTasks()
	found := false

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Description = newDesc
			tasks[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if found {
		SaveTasks(tasks)
		fmt.Printf("Task %d updated successfully\n", id)
	} else {
		fmt.Printf("Error: Task %d not found\n", id)
	}
}

func DeleteTask(id int) {
	tasks, _ := LoadTasks()
	newTasks := []Task{}
	found := false

	for _, t := range tasks {
		if t.ID == id {
			found = true
			continue
		}
		newTasks = append(newTasks, t)
	}

	if found {
		SaveTasks(newTasks)
		fmt.Printf("Task %d deleted\n", id)
	} else {
		fmt.Printf("Error: Task %d not found\n", id)
	}
}

func UpdateStatus(id int, status string) {
	tasks, _ := LoadTasks()
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now()
			SaveTasks(tasks)
			fmt.Printf("Task %d marked as %s\n", id, status)
			return
		}
	}
	fmt.Printf("Error: Task %d not found\n", id)
}

func ListTasks(filter string) {
	tasks, _ := LoadTasks()
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	fmt.Printf("%-3s | %-20s | %-12s\n", "ID", "Description", "Status")
	fmt.Println("-------------------------------------------")
	for _, t := range tasks {
		if filter == "" || t.Status == filter {
			fmt.Printf("%-3d | %-20s | %-12s\n", t.ID, t.Description, t.Status)
		}
	}
}