package functions

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
)

func DeleteTask() {
	if len(os.Args) > 2 {
		if os.Args[2] == "all" {
			err := os.Remove(path)
			if err != nil {
				fmt.Println("Erreur suppression:", err)
				return
			}
			fmt.Println("🗑️ All tasks deleted successfully")
			return
		}
	}
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Erreur ouverture:", err)
		return
	}
	reader := csv.NewReader(file)
	records, _ := reader.ReadAll()
	file.Close()

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter task ID to delete: ")
	scanner.Scan()
	taskID := scanner.Text()

	file, err = os.Create(path)
	if err != nil {
		fmt.Println("Erreur création:", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, record := range records {
		i := 1
		if record[0] != taskID {
			record[0] = fmt.Sprintf("%d", i)
			writer.Write(record)
			i++
		}
	}

	fmt.Println("🗑️ Task deleted successfully")
}
