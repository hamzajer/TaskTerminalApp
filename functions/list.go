package functions

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func LoadTasks(path string, app *tview.Application, PagePrincipale tview.Primitive) {
	fRead, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	records, err := csv.NewReader(fRead).ReadAll()
	if err != nil {
		fmt.Println("Erreur lecture: ", err)
		return
	}

	taskView := tview.NewTextView().SetDynamicColors(true).SetWrap(true).SetScrollable(true).SetWordWrap(true)
	taskView.SetChangedFunc(func() {
		app.Draw()
	})
	text := ""
	for i, record := range records {
		text += fmt.Sprintf(
			"[yellow]%d.[-] [white]%s[-]\n  [cyan]Description:[-] %s\n  [green]Due:[-] %s   [green]%s\n\n",
			i+1, record[0], record[1], record[2], record[3],
		)
	}
	taskView.SetText(text)
	buttonRow := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(tview.NewBox().SetBackgroundColor(tcell.NewRGBColor(58, 38, 130)), 0, 1, false). // Left spacer
		AddItem(
			tview.NewButton("Go back to main page").SetSelectedFunc(func() {
				app.SetRoot(PagePrincipale, true)
			}),
													20, 0, true). // Min width 20 (adjust if label changes), weight 0, fixed=false (content-sized)
		AddItem(tview.NewBox().SetBackgroundColor(tcell.NewRGBColor(58, 38, 130)), 0, 1, false) // Right spacer

	window := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(taskView, tview.TabSize-10, 4, false).
		AddItem(tview.NewBox().SetBackgroundColor(tcell.NewRGBColor(58, 38, 130)), 0, 1, false).
		AddItem(buttonRow, 1, 1, true) //
	fRead.Close()

	app.SetRoot(window, true).EnableMouse(true)
}
