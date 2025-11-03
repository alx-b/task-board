package gui

import (
	"fmt"
	"strings"

	"github.com/aarzilli/nucular"
	"github.com/aarzilli/nucular/rect"
)

func (a *App) mainPage(w *nucular.Window) {
	w.Row(24).StaticScaled(50, 150, 0, 80, 80)
	if w.ButtonText("New") {
		a.page = ADD_PROJECT
	}
	w.Label("Project", "LC")
	a.updateDropdown(w)
	if a.choices[0] != "none" {
		if w.ButtonText("Update") {
			a.inputs[0].Buffer = []rune(a.board.Project().Name)
			a.inputs[1].Buffer = []rune(strings.Join(a.board.Project().Statuses, ","))
			a.page = UPDATE_PROJECT
		}
		a.redButtonColor()
		if w.ButtonText("Delete") {
			a.mainWindow.PopupOpen("Delete", nucular.WindowMovable|nucular.WindowDynamic|nucular.WindowNoScrollbar, rect.Rect{X: 200, Y: 200, W: 230, H: 150}, true, func(w *nucular.Window) {
				w.Row(24).StaticScaled(0)
				w.Label("Delete?", "LC")
				w.Row(24).StaticScaled(0, 0)
				if w.ButtonText("Yes") {
					a.board.DeleteProject(a.choices[a.selectedIndex])
					a.choices = []string{"none"}
					a.choices = append(a.choices, a.board.GetProjectNames()...)
					a.selectedIndex = 0
					a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
					w.Close()
				}
				if w.ButtonText("No") {
					w.Close()
				}
			})
		}
		a.defaultButtonColor()
	}

	a.updateColumns(w)
	w.Row(24).StaticScaled(150, 0)
	if a.choices[0] != "none" {
		if w.ButtonText("Add Task") {
			a.page = ADD_TASK
		}
	}

}

func (a *App) updateDropdown(w *nucular.Window) {
	dropdownPreviousSelectedIndex := a.selectedIndex
	a.selectedIndex = w.ComboSimple(a.choices, a.selectedIndex, 24)
	if dropdownPreviousSelectedIndex != a.selectedIndex {
		if a.choices[0] == "none" {
			a.choices = a.choices[1:]
			a.selectedIndex--
			a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
			return
		}
		a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
	}
}

func (a *App) updateColumns(w *nucular.Window) {
	statuses := a.board.GetPossibleStatusForProject()
	w.Row(24).Dynamic(len(statuses))
	for _, status := range statuses {
		w.Label(status, "CC")
	}

	tasksByStatus := a.board.TasksByStatus()
	w.Row(400).Dynamic(len(statuses))
	for j, status := range statuses {
		if gl, win := nucular.GroupListStart(
			w,
			len(tasksByStatus[status]),
			fmt.Sprintf("test%s", "ok"),
			nucular.WindowBorder,
		); win != nil {
			for gl.Next() {
				i := gl.Index()
				win.Row(32).StaticScaled(20, 0, 20)
				if j != 0 {
					if win.ButtonText("<") {
						a.board.ChangeTaskToPreviousStatus(tasksByStatus[status][i])
					}
				} else {
					win.Spacing(1)
				}

				if win.ButtonText(fmt.Sprintf("%s", tasksByStatus[status][i].Name)) {
					a.selectedTask = &tasksByStatus[status][i]
					a.inputDisabled.Buffer = []rune(a.selectedTask.Description)
					a.page = DETAIL_TASK
				}

				if j != len(statuses)-1 {
					if win.ButtonText(">") {
						a.board.ChangeTaskToNextStatus(tasksByStatus[status][i])
					}
				} else {
					win.Spacing(1)
				}

				win.Row(16).Dynamic(1)
				win.Spacing(1)
			}
		}
	}
}
