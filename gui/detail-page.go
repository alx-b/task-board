package gui

import (
	"github.com/aarzilli/nucular"
	"github.com/aarzilli/nucular/rect"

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
		a.inputs[0].Buffer = []rune(a.selectedTask.Name)
		a.inputs[1].Buffer = []rune(a.selectedTask.Description)
		a.page = UPDATE_TASK
	}
	a.redButtonColor()
	if w.ButtonText("Delete") {
		a.mainWindow.PopupOpen("Delete", nucular.WindowMovable|nucular.WindowDynamic|nucular.WindowNoScrollbar, rect.Rect{X: 200, Y: 200, W: 230, H: 150}, true, func(w *nucular.Window) {
			w.Row(24).StaticScaled(0)
			w.Label("Delete?", "LC")
			w.Row(24).StaticScaled(0, 0)
			if w.ButtonText("Yes") {
				a.board.DeleteTask(a.selectedTask.Id)
				w.Close()
				a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
				a.selectedTask = &logic.Task{}
				a.page = MAIN
			}
			if w.ButtonText("No") {
				w.Close()
			}
		})
	}
	a.defaultButtonColor()
	w.Row(20).Dynamic(1)
	w.Label("Project: "+a.selectedTask.Project, "LC")
	w.Label("Name: "+a.selectedTask.Name, "LC")
	w.Label("Status: "+a.selectedTask.Status, "LC")
	w.Label("Description:", "LC")
	w.Row(400).Dynamic(1)
	a.inputDisabled.Edit(w)

}
