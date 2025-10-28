package gui

import (
	"fmt"
	"strings"

	"github.com/aarzilli/nucular"
	"github.com/aarzilli/nucular/style"

	"github.com/alx-b/task-board/logic"
)

type Page int

const (
	MAIN Page = iota
	ADD_TASK
	DETAIL_TASK
	ADD_PROJECT
)

type App struct {
	mainWindow      nucular.MasterWindow
	board           logic.Board
	selectedTask    *logic.Task
	selectedIndex   int
	choices         []string
	inputs          [2]nucular.TextEditor
	page            Page
	inputDisabled   nucular.TextEditor
	lastProjectName string
}

func NewApp(board logic.Board) App {
	app := App{
		board:         board,
		selectedIndex: 0,
		choices:       []string{"none"},
		inputs:        [2]nucular.TextEditor{{}, {}},
		page:          0,
	}
	app.inputDisabled.Flags = nucular.EditReadOnly | nucular.EditMultiline | nucular.EditSelectable | nucular.EditField

	for i := range app.inputs {
		app.inputs[i].Flags = nucular.EditSelectable | nucular.EditField
		app.inputs[i].SingleLine = true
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
	a.titleBar(w)

	switch a.page {
	case MAIN:
		a.mainPage(w)
	case ADD_TASK:
		a.addTaskPage(w)
	case DETAIL_TASK:
		a.detailPage(w)
	case ADD_PROJECT:
		a.addProjectPage(w)
	}
}

func (a *App) titleBar(w *nucular.Window) {
	w.Row(24).StaticScaled(0, 32)
	w.Label("Task Board", "CC")
	if w.ButtonText("X") {
		a.mainWindow.Close()
	}
}

func (a *App) mainPage(w *nucular.Window) {
	w.Row(24).StaticScaled(50, 150, 0, 80, 80)
	if w.ButtonText("New") {
		a.page = ADD_PROJECT
	}
	w.Label("Project", "LC")
	a.updateDropdown(w)
	if w.ButtonText("Update") {

	}
	if w.ButtonText("Delete") {
		a.board.DeleteProject(a.choices[a.selectedIndex])
		a.choices = []string{"none"}
		a.choices = append(a.choices, a.board.GetProjectNames()...)
		a.selectedIndex = 0
		a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
		return
	}

	a.updateColumns(w)
	w.Row(24).StaticScaled(150, 0)
	if w.ButtonText("Add Task") {
		a.page = ADD_TASK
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
		if gl, win := nucular.GroupListStart(w, len(tasksByStatus[status]), fmt.Sprintf("test%s", "ok"), nucular.WindowBorder); win != nil {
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

func (a *App) addTaskPage(w *nucular.Window) {
	w.Row(24).StaticScaled(150, 0)
	if w.ButtonText("Back") {
		a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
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
		a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
		a.lastProjectName = ""
		a.page = MAIN
	}
	w.Spacing(1)
	w.Row(24).Dynamic(2)

	labelTexts := []string{"Name", "Statuses"}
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

func (a *App) detailPage(w *nucular.Window) {
	w.Row(24).StaticScaled(100, 0, 100, 100)
	if w.ButtonText("Back") {
		a.selectedTask = &logic.Task{}
		a.page = MAIN
	}
	w.Spacing(1)
	if w.ButtonText("Update") {

	}
	if w.ButtonText("Delete") {

	}
	w.Row(20).Dynamic(1)
	w.Label("Project: "+a.selectedTask.Project, "LC")
	w.Label("Name: "+a.selectedTask.Name, "LC")
	w.Label("Status: "+a.selectedTask.Status, "LC")
	w.Row(400).Dynamic(1)
	a.inputDisabled.Edit(w)

}
