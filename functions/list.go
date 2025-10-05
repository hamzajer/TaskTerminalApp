package functions

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/fatih/color"
)

func ListTasks() {
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture:", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Erreur lecture:", err)
		return
	}

	if len(records) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	fmt.Println("📋 Tasks:")
	for _, record := range records {
		if record[6] == "true" {
			color.Green("Task ID: %s\n", record[0])
			color.Green("Task Name: %s\n", record[1])
			fmt.Printf("Description: %s\n", record[2])
			color.Green("Status: Completed\n")
			fmt.Println("-------------------------")
			continue
		}
		if record[5] == "3" {
			fmt.Printf("Task ID: %s\n", record[0])
			color.Red("Task Name: %s\n", record[1])
			fmt.Printf("Description: %s\n", record[2])
			fmt.Printf("Due Date: %s\n", record[3])
			fmt.Printf("Time Remaining: %s\n", record[4])
			color.Red("Priority: %s\n", record[5])
			fmt.Println("-------------------------")
		}
		if record[5] == "2" {
			fmt.Printf("Task ID: %s\n", record[0])
			color.Yellow("Task Name: %s\n", record[1])
			fmt.Printf("Description: %s\n", record[2])
			fmt.Printf("Due Date: %s\n", record[3])
			fmt.Printf("Time Remaining: %s\n", record[4])
			color.Yellow("Priority: %s\n", record[5])
			fmt.Println("-------------------------")
		}
		if record[5] == "1" {
			fmt.Printf("Task ID: %s\n", record[0])
			fmt.Printf("Task Name: %s\n", record[1])
			fmt.Printf("Description: %s\n", record[2])
			fmt.Printf("Due Date: %s\n", record[3])
			fmt.Printf("Time Remaining: %s\n", record[4])
			fmt.Printf("Priority: %s\n", record[5])
			fmt.Println("-------------------------")
		}
	}
}
