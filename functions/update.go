package functions

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func UpdateTasks(file *os.File, app *tview.Application, PagePrincipale *tview.Flex) {
	form := tview.NewForm()
	form.AddInputField("Enter Task ID to update", "", 0, nil, nil)
	form.SetTitle("Update Task").
		SetBorder(true).
		SetTitleAlign(tview.AlignCenter).
		SetBorderAttributes(tcell.AttrBold)
	form.SetBackgroundColor(tcell.NewRGBColor(58, 38, 130))

	form.AddButton("Update", func() {
		idField := form.GetFormItemByLabel("Enter Task ID to update").(*tview.InputField)
		Id := idField.GetText()

		// Revenir au début du fichier avant de relire
		file.Seek(0, 0)

		reader := csv.NewReader(file)
		records, err := reader.ReadAll()
		if err != nil {
			fmt.Println("Erreur lecture:", err)
			return
		}

		found := false
		for i, record := range records {
			sId, _ := strconv.Atoi(Id)
			sId-- // Ajuster pour l'index basé sur 0
			if i == sId {
				found = true
				Form2 := tview.NewForm()

				Form2.AddInputField("Task Name", record[1], 0, nil, nil)
				Form2.AddInputField("Description", record[2], 0, nil, nil)
				Form2.AddInputField("Due Date (DD-MM-YYYY)", record[3], 0, nil, nil)
				Form2.AddDropDown("Priority", []string{"Low", "Medium", "High"}, 0, nil)
				done := false
				if len(record) > 6 && record[6] == "true" {
					done = true
				}
				Form2.AddCheckbox("Done", done, nil)

				Form2.SetTitle("Update Task").
					SetBorder(true).
					SetTitleAlign(tview.AlignCenter).
					SetBorderAttributes(tcell.AttrBold)
				Form2.SetBackgroundColor(tcell.NewRGBColor(58, 38, 130))

				Form2.AddButton("Update", func() {
					name := Form2.GetFormItemByLabel("Task Name").(*tview.InputField).GetText()
					desc := Form2.GetFormItemByLabel("Description").(*tview.InputField).GetText()
					dueDate := Form2.GetFormItemByLabel("Due Date (DD-MM-YYYY)").(*tview.InputField).GetText()
					_, priorityStr := Form2.GetFormItemByLabel("Priority").(*tview.DropDown).GetCurrentOption()
					status := Form2.GetFormItemByLabel("Done").(*tview.Checkbox).IsChecked()

					// Mise à jour des valeurs dans le slice
					records[i][0] = name
					records[i][1] = desc
					records[i][2] = dueDate
					records[i][4] = priorityStr
					records[i][5] = fmt.Sprintf("%t", status)

					layout := "02-01-2006"
					dueDateParsed, err := time.Parse(layout, dueDate)
					if err == nil {
						diff := time.Until(dueDateParsed).Hours() / 24
						records[i][3] = fmt.Sprintf("%.0f days", diff)
					}

					// On réécrit le fichier
					path := file.Name()
					file.Close()

					newFile, err := os.Create(path)
					if err != nil {
						fmt.Println("Erreur création fichier:", err)
						return
					}
					writer := csv.NewWriter(newFile)
					writer.WriteAll(records)
					writer.Flush()
					newFile.Close()

					// Retour au formulaire principal
					app.SetRoot(form, true)
				})

				app.SetRoot(Form2, true)
				break
			}
		}

		if !found {
			modal := tview.NewModal().
				SetText("Task ID not found").
				AddButtons([]string{"OK"}).
				SetDoneFunc(func(buttonIndex int, buttonLabel string) {
					app.SetRoot(form, true)
				})
			app.SetRoot(modal, true)
		}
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
		AddItem(form, tview.TabSize-5, 7, true).
		AddItem(buttonRow, 1, 2, false).
		AddItem(tview.NewBox().SetBackgroundColor(tcell.NewRGBColor(58, 38, 130)), 1, 0, false)
	app.SetRoot(window, true).EnableMouse(true)
}
