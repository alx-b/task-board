package gui

import (
	"github.com/aarzilli/nucular"
)

func (a *App) addTaskPage(w *nucular.Window) {
	w.Row(24).StaticScaled(150, 0)
	if w.ButtonText("Back") {
		a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
		for i := range a.inputs {
			a.inputs[i].Buffer = []rune{}
		}
		a.page = MAIN
	}
	w.Spacing(1)
	w.Row(24).Dynamic(2)

	labelTexts := []string{"Name", "Description"}
	for i := range a.inputs {
		w.Label(labelTexts[i], "LC")
		if labelTexts[i] == "Description" {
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
		a.board.SaveTask(
			string(a.inputs[0].Buffer),
			string(a.inputs[1].Buffer),
			a.choices[a.selectedIndex],
		)
		for i := range a.inputs {
			a.inputs[i].Buffer = []rune{}
		}
	}
}
