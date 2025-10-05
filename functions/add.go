package functions

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/mergestat/timediff"
)

const path string = "/home/jermouni/Documents/tasks/data.csv"
const layout = "02-01-2006"

type Task struct {
	ID            int
	Name          string
	Description   string
	TimeRemaining string
	Priority      int
	DueDate       time.Time
	Done          bool
}

func AddTask() {
	// Ouvrir pour lire le nombre de lignes
	fRead, err := os.Open(path)
	if err != nil && !os.IsNotExist(err) {
		fmt.Println("Erreur ouverture:", err)
		return
	}
	count := 0
	if err == nil {
		count, _ = LineCounter(fRead)
		fRead.Close()
	}

	// Ouvrir en écriture/append
	fWrite, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Erreur écriture:", err)
		return
	}
	defer fWrite.Close()

	writer := csv.NewWriter(fWrite)
	defer writer.Flush()

	scanner := bufio.NewScanner(os.Stdin)
	NewTask := Task{ID: count + 1}

	fmt.Print("Enter task name: ")
	scanner.Scan()
	NewTask.Name = scanner.Text()

	fmt.Print("Enter task description: ")
	scanner.Scan()
	NewTask.Description = scanner.Text()

	fmt.Print("Enter due date: format dd-MM-yyyy: ")
	scanner.Scan()
	dueDateStr := scanner.Text()
	NewTask.DueDate, _ = time.Parse(layout, dueDateStr)
	dueDate, err := time.Parse(layout, dueDateStr)
	if err != nil {
		fmt.Println("❌ Erreur de format (utilise dd-MM-yyyy):", err)
		return
	}

	// ✅ Calcul du délai restant
	duration := time.Until(dueDate)
	diff := timediff.TimeDiff(time.Now().Add(time.Duration(duration.Seconds()) * time.Second))
	println("⏳ Time remaining:", diff)
	NewTask.Done = false

	fmt.Print("Enter task priority (1-3): 1 (low), 2 (medium), 3 (high): ")
	scanner.Scan()
	NewTask.Priority, _ = strconv.Atoi(scanner.Text())

	NewTask.TimeRemaining = diff
	if err := writer.Write([]string{
		fmt.Sprintf("%d", NewTask.ID),
		NewTask.Name,
		NewTask.Description,
		NewTask.DueDate.Format(layout),
		NewTask.TimeRemaining,
		fmt.Sprintf("%d", NewTask.Priority),
		fmt.Sprintf("%t", NewTask.Done),
	}); err != nil {
		fmt.Println("Erreur écriture:", err)
		return
	}

	fmt.Println("✅ Task added successfully")
}
