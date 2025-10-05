package functions

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"github.com/mergestat/timediff"
)

func Update() {
	ListTasks()
	fmt.Println("Enter a valid Id")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	Id := scanner.Text()
	file, _ := os.Open(path)
	reader := csv.NewReader(file)
	records, _ := reader.ReadAll()
	fmt.Println("Enter the field to change: Name   Description   DueDate       TimeRemaining Priority  Status")
	scanner.Scan()
	field := scanner.Text()
	for _, records := range records {
		if records[0] == Id {
			switch field {
			case "Name":
				fmt.Println("Enter the new Name")
				scanner.Scan()
				records[1] = scanner.Text()
			case "Description":
				fmt.Println("Enter the new Description")
				scanner.Scan()
				records[2] = scanner.Text()
			case "DueDate":
				fmt.Println("Enter the new DueDate format dd-MM-yyyy:")
				scanner.Scan()
				date, _ := time.Parse(layout, scanner.Text())
				records[3] = date.Format(layout)
				duration := time.Until(date)
				diff := timediff.TimeDiff(time.Now().Add(time.Duration(duration.Seconds()) * time.Second))
				records[4] = diff
			case "Status":
				fmt.Println("Enter the new Status (true/false)")
				scanner.Scan()
				records[6] = scanner.Text()
			case "Priority":
				fmt.Println("Enter the new Priority (1-3)")
				scanner.Scan()
				records[5] = scanner.Text()
			default:
				fmt.Println("Invalid field")
				return
			}
		}

	}
	os.Remove(path)
	file, err := os.Create(path)
	if err != nil {
		fmt.Println("Erreur de création:", err)
		return
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	writer.WriteAll(records)
	writer.Flush()
	fmt.Println("Task updated successfully")
}
