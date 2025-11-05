package gui

import (
	"fmt"
	"strings"

	"github.com/aarzilli/nucular"
)

func (a *App) addProjectPage(w *nucular.Window) {
	w.Row(24).StaticScaled(150, 0)
	if w.ButtonText("Back") {
		a.choices = a.board.GetProjectNames()
		for i := range a.choices {
			if a.choices[i] == a.lastProjectName {
				a.selectedIndex = i
				break
			}
		}
		if len(a.choices) < 1 {
			a.choices = []string{"none"}
		}
		a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
		a.lastProjectName = ""
		for i := range a.inputs {
			a.inputs[i].Buffer = []rune{}
		}
		a.page = MAIN
	}
	w.Spacing(1)
	w.Row(24).Dynamic(2)

	labelTexts := []string{"Name", "Statuses  ex: one,two,my long column name"}
	for i := range a.inputs {
		w.Label(labelTexts[i], "LC")
		if labelTexts[i] == "Statuses" {
			w.Spacing(1)
			w.Row(200).Dynamic(1)
			a.inputs[i].Flags = nucular.EditMultiline
			a.inputs[i].Edit(w)
		} else {
			a.inputs[i].Edit(w)
		}
	}
	w.Row(24).Dynamic(2)
	w.Spacing(2)
	w.Spacing(1)
	if w.ButtonText("Add") {
		err := a.board.SaveProject(
			string(a.inputs[0].Buffer),
			strings.Split(string(a.inputs[1].Buffer), ","),
		)
		if err != nil {
			fmt.Println("Error with save project")
			return
		}
		a.lastProjectName = string(a.inputs[0].Buffer)
		for i := range a.inputs {
			a.inputs[i].Buffer = []rune{}
		}
	}
}
