package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		showHelp()
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Error: Masukkan deskripsi")
			return
		}
		AddTask(os.Args[2])
	case "list":
		filter := ""
		if len(os.Args) > 2 {
			filter = os.Args[2]
		}
		ListTasks(filter)
	case "update":
		if len(os.Args) < 4 {
			fmt.Println("Usage: update <id> <desc>")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		UpdateTask(id, os.Args[3])
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: delete <id>")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		DeleteTask(id)
	case "mark-in-progress":
		id, _ := strconv.Atoi(os.Args[2])
		UpdateStatus(id, StatusInProgress)
	case "mark-done":
		id, _ := strconv.Atoi(os.Args[2])
		UpdateStatus(id, StatusDone)
	default:
		showHelp()
	}
}

func showHelp() {
	fmt.Println("Commands: add, list, update, delete, mark-in-progress, mark-done")
}