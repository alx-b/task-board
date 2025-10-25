package gui

import (
	"fmt"

	"github.com/aarzilli/nucular"
	"github.com/aarzilli/nucular/style"

	"github.com/alx-b/task-board/logic"
)

type App struct {
	mainWindow    nucular.MasterWindow
	board         logic.Board
	selectedIndex int
	choices       []string
}

func NewApp(board logic.Board) App {
	app := App{
		board:         board,
		selectedIndex: 0,
		choices:       []string{"none"},
	}
	app.choices = append(app.choices, app.board.GetProjectNames()...)

	app.mainWindow = nucular.NewMasterWindow(nucular.WindowNoScrollbar, "Task Board", app.updateLoop)
	app.mainWindow.SetStyle(style.FromTheme(style.DarkTheme, 1.2))

	return app
}

func (a *App) Run() {
	a.mainWindow.Main()
}

func (a *App) updateLoop(w *nucular.Window) {
	w.Row(24).StaticScaled(0, 32)
	w.Label("Task Board", "CC")
	if w.ButtonText("X") {
		a.mainWindow.Close()
	}

	w.Row(24).StaticScaled(150, 0)
	w.Label("Project", "LC")

	a.updateDropdown(w)
	a.updateColumns(w)
	w.Row(24).StaticScaled(150, 0)
	if w.ButtonText("Add Task") {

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

	tasksByStatus := a.board.SplitTasksByStatuses()
	w.Row(400).Dynamic(len(statuses))
	for j, status := range statuses {
		if gl, win := nucular.GroupListStart(w, len(tasksByStatus[status]), fmt.Sprintf("test%s", "ok"), nucular.WindowBorder); win != nil {
			for gl.Next() {
				i := gl.Index()
				win.Row(32).StaticScaled(20, 0, 20)
				if j != 0 {
					if win.ButtonText("<") {
						t := a.board.ChangeTaskToPreviousStatus(tasksByStatus[status][i])
						a.board.UpdateTask(t)
					}
				} else {
					win.Spacing(1)
				}

				if win.ButtonText(fmt.Sprintf("%s", tasksByStatus[status][i].Name)) {
				}

				if j != len(statuses)-1 {
					if win.ButtonText(">") {
						t := a.board.ChangeTaskToNextStatus(tasksByStatus[status][i])
						a.board.UpdateTask(t)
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
