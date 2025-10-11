package main

import (
	"fmt"
	"os"
	"tasks/functions"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const path string = "/home/jermouni/Documents/tasks/data.csv"
const layout = "02-01-2006"

var PagePrincipale *tview.Flex = tview.NewFlex()

const banner = `
########    ###     ######  ##    ##  ######  
   ##      ## ##   ##    ## ##   ##  ##    ## 
   ##     ##   ##  ##       ##  ##   ##       
   ##    ##     ##  ######  #####     ######  
   ##    #########       ## ##  ##         ## 
   ##    ##     ## ##    ## ##   ##  ##    ## 
   ##    ##     ##  ######  ##    ##  ######  `

func main() {
	tview.Styles.PrimitiveBackgroundColor = tcell.NewRGBColor(58, 38, 130)
	tview.Styles.ContrastBackgroundColor = tcell.NewRGBColor(58, 38, 130)
	tview.Styles.MoreContrastBackgroundColor = tcell.NewRGBColor(58, 38, 130)
	fRead, err := os.Open(path)

	// Update the homeText creation to explicitly set text color for visibility on dark background
	homeText := tview.NewTextView().
		SetDynamicColors(true).
		SetWrap(true).
		SetScrollable(true).
		SetWordWrap(true).
		SetTextColor(tcell.ColorYellow) // Add this: Yellow text on dark bg
	homeText.SetText(fmt.Sprintf("%v\n\n[::b]Welcome to TASKS by Jermouni![::-]\n\nPress [#ffffff][::b]Enter[::-] to start.", banner)).SetTextAlign(tview.AlignCenter)

	if err != nil && !os.IsNotExist(err) {
		fmt.Println("Erreur ouverture:", err)
		fRead.Close()
		fRead, err = os.Create(path)
		if err != nil {
			fmt.Println("Erreur création:", err)
			os.Exit(1)
		}
	}
	app := tview.NewApplication()

	box := tview.NewBox().
		SetBorder(true).
		SetTitle("[::b][#FFD700]TASKS MENU[::-]").
		SetTitleAlign(tview.AlignCenter).
		SetBorderAttributes(tcell.AttrBold).
		SetBorderColor(tcell.NewRGBColor(58, 38, 130)).
		SetBorderPadding(100, 0, 0, 0).
		SetBackgroundColor(tcell.NewRGBColor(58, 38, 130)) // dark purple-blue

	form := tview.NewForm().
		AddInputField("📋 Task Name", "", 0, nil, nil).
		AddInputField("📝 Description", "", 0, nil, nil).
		AddInputField("📅 Due Date (DD-MM-YYYY)", "", 0, nil, nil).
		AddDropDown("⭐ Priority", []string{"Low", "Medium", "High"}, 0, nil).
		AddCheckbox("✅ Done", false, nil)

	form.AddButton("💾 Save", func() {
		functions.Save(app, form, PagePrincipale)
	})
	form.AddButton("❌ Cancel", func() {
		app.Stop()
		os.Exit(0)
	})
	form.SetBorder(true).
		SetTitle("[::b][#00FFFF]New Task Form[::-]").
		SetTitleAlign(tview.AlignCenter).
		SetBorderPadding(1, 1, 4, 4).
		SetBackgroundColor(tcell.NewRGBColor(6, 4, 64))
	list := tview.NewList().ShowSecondaryText(false).
		AddItem("Add Task", "Add a new task", 'a', func() { app.SetRoot(form, true).EnableMouse(true) }).
		AddItem("List Tasks", "List all tasks", 'l', func() { functions.LoadTasks(path, app, PagePrincipale) }).
		AddItem("Delete Task", "Delete a task", 'd', func() { functions.DeleteTasks(fRead, app, PagePrincipale) }).
		AddItem("Update Task", "Update a task", 'u', func() { functions.UpdateTasks(fRead, app, PagePrincipale) }).
		AddItem("Quit", "Press to exit", 'q', func() {
			app.Stop()
			os.Exit(0)
		})

	filler := tview.NewBox().SetBackgroundColor(tcell.NewRGBColor(58, 38, 130))
	list.SetBackgroundColor(tcell.NewRGBColor(58, 38, 130))
	list.SetSelectedBackgroundColor(tcell.NewRGBColor(113, 163, 245)) // purple
	PagePrincipale.SetDirection(tview.FlexRow).
		AddItem(filler, 1, 1, false).
		AddItem(box, 3, 2, false).
		AddItem(list, 0, 6, true)

	homeText.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			app.SetRoot(PagePrincipale, true)
			return nil
		}

		return event
	})
	app.SetRoot(homeText, true).Run()
}
