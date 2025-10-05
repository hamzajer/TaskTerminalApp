package main

import (
	"fmt"
	"os"
	"tasks/functions"
	"time"
)

const path string = "/home/jermouni/Documents/tasks/data.csv"
const layout = "02-01-2006"

type Task struct {
	ID            int
	Name          string
	Description   string
	DueDate       time.Time
	TimeRemaining string
	Priority      int
	Done          bool
}

func main() {
	if len(os.Args) <= 1 {
		fmt.Println("Usage: tasks <add|list|delete>")
		return
	}
	command := os.Args[1]

	switch command {
	case "add":
		functions.AddTask()
	case "list":
		functions.ListTasks()
	case "delete":
		functions.DeleteTask()
	case "update":
		functions.Update()
	default:
		fmt.Println("Unknown command:", command)
	}
}
