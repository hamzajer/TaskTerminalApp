package functions

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func DeleteTasks(fRead *os.File, app *tview.Application, PagePrincipale *tview.Flex) {
	form := tview.NewForm()
	form.AddInputField("Enter Task ID to delete", "", 0, nil, nil)
	form.AddButton("Delete", func() {
		idField := form.GetFormItemByLabel("Enter Task ID to delete").(*tview.InputField)
		idText := idField.GetText()
		var Id int
		fmt.Sscanf(idText, "%d", &Id)
		if Id <= 0 {
			os.Exit(0)
		}
		DeleteRecord(fRead, Id-1)
		app.Stop()
		os.Exit(0)
	})
	buttonRow := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(tview.NewBox().SetBackgroundColor(tcell.NewRGBColor(58, 38, 130)), 0, 1, false). // Left spacer
		AddItem(
			tview.NewButton("Go back to main page").
				SetSelectedFunc(func() {
					app.SetRoot(PagePrincipale, true)
				}),
			20, 0, true, // Min width 20 (adjust if label changes), weight 0, fixed=false (content-sized)
		).
		AddItem(tview.NewBox().SetBackgroundColor(tcell.NewRGBColor(58, 38, 130)), 0, 1, false) // Right spacer
	window := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(form, tview.TabSize-10, 4, true).
		AddItem(buttonRow, 1, 2, false).
		AddItem(tview.NewBox().SetBackgroundColor(tcell.NewRGBColor(58, 38, 130)), 1, 0, false)
	app.SetRoot(window, true).EnableMouse(true)

}
func DeleteRecord(fRead *os.File, index int) {
	records, err := csv.NewReader(fRead).ReadAll()
	if err != nil {
		fmt.Println("Erreur lecture: ", err)
		os.Exit(0)
	}
	fRead.Close()
	os.Remove(path)
	os.Create(path)
	file, _ := os.Open(path)
	w := csv.NewWriter(file)
	for i, data := range records {
		if i == index {
			continue
		}
		w.Write(data)
	}
	w.Flush()
	file.Close()
}
