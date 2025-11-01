package gui

import (
	"github.com/aarzilli/nucular"

	"github.com/alx-b/task-board/logic"
)

func (a *App) detailPage(w *nucular.Window) {
	w.Row(24).StaticScaled(100, 0, 100, 100)
	if w.ButtonText("Back") {
		a.selectedTask = &logic.Task{}
		a.page = MAIN
	}
	w.Spacing(1)
	if w.ButtonText("Update") {

	}
	a.redButtonColor()
	if w.ButtonText("Delete") {

	}
	a.defaultButtonColor()
	w.Row(20).Dynamic(1)
	w.Label("Project: "+a.selectedTask.Project, "LC")
	w.Label("Name: "+a.selectedTask.Name, "LC")
	w.Label("Status: "+a.selectedTask.Status, "LC")
	w.Row(400).Dynamic(1)
	a.inputDisabled.Edit(w)

}
