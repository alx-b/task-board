package gui

import (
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
	UPDATE_PROJECT
)

type App struct {
	name       string
	mainWindow nucular.MasterWindow
	board      logic.Board
	page       Page
	// dropdown
	selectedIndex int
	choices       []string
	// details page
	selectedTask *logic.Task
	// add/update page
	inputs          [2]nucular.TextEditor
	inputDisabled   nucular.TextEditor
	lastProjectName string
}

func NewApp(board logic.Board) App {
	app := App{
		name:          "Task Board",
		board:         board,
		selectedIndex: 0,
		choices:       []string{"none"},
		inputs:        [2]nucular.TextEditor{{}, {}},
		page:          0,
	}
	app.inputDisabled.Flags = nucular.EditReadOnly |
		nucular.EditMultiline |
		nucular.EditSelectable |
		nucular.EditField

	for i := range app.inputs {
		app.inputs[i].Flags = nucular.EditSelectable | nucular.EditField
		app.inputs[i].SingleLine = true
	}
	app.choices = append(app.choices, app.board.GetProjectNames()...)

	app.mainWindow = nucular.NewMasterWindow(
		nucular.WindowNoScrollbar,
		app.name,
		app.updateLoop,
	)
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
	case UPDATE_PROJECT:
		a.updateProjectPage(w)
	}
}

func (a *App) titleBar(w *nucular.Window) {
	w.Row(24).StaticScaled(0, 32)
	w.Label(a.name, "CC")
	if w.ButtonText("X") {
		a.mainWindow.Close()
	}
}
