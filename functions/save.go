package functions

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"github.com/mergestat/timediff"
	"github.com/rivo/tview"
)

func Save(app *tview.Application, form *tview.Form, PagePrincipale *tview.Flex) {
	nameField := form.GetFormItemByLabel("📋 Task Name").(*tview.InputField)
	descField := form.GetFormItemByLabel("📝 Description").(*tview.InputField)
	dueDateField := form.GetFormItemByLabel("📅 Due Date (DD-MM-YYYY)").(*tview.InputField)
	Priority := form.GetFormItemByLabel("⭐ Priority").(*tview.DropDown)
	_, priorityStr := Priority.GetCurrentOption()
	Status := form.GetFormItemByLabel("✅ Done").(*tview.Checkbox)
	status := Status.IsChecked()

	name := nameField.GetText()
	desc := descField.GetText()
	dueDate := dueDateField.GetText()

	dueDateParsed, _ := time.Parse(layout, dueDate)
	duration := time.Until(dueDateParsed)
	diff := timediff.TimeDiff(time.Now().Add(time.Duration(duration.Seconds()) * time.Second))
	fWrite, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer fWrite.Close()

	writer := csv.NewWriter(fWrite)
	writer.Write([]string{name, desc, dueDate, diff, priorityStr, fmt.Sprintf("%t", status)})
	writer.Flush()
	app.SetRoot(PagePrincipale, true)

}
