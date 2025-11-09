package gui

import (
	"fmt"
	"strings"

	"github.com/aarzilli/nucular"
)

func (a *App) updateProjectPage(w *nucular.Window) {
	w.Row(24).StaticScaled(150, 0)
	if w.ButtonText("Back") {
		a.choices = a.board.GetProjectNames()
		// for i := range a.choices {
		// 	if a.choices[i] == a.lastProjectName {
		// 		a.selectedIndex = i
		// 		break
		// 	}
		// }
		a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
		// a.lastProjectName = ""
		for i := range a.inputs {
			a.inputs[i].Buffer = []rune{}
		}
		a.page = MAIN
	}
	w.Spacing(1)
	w.Row(32).Dynamic(2)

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
	if w.ButtonText("Update") {
		oldStatuses := a.board.Project().Statuses
		projectName := string(a.inputs[0].Buffer)
		statuses := strings.Split(string(a.inputs[1].Buffer), ",")
		err := a.board.UpdateProject(
			projectName,
			statuses,
			a.board.Project().Id,
		)
		if err != nil {
			fmt.Println("Error with save project")
			return
		}

		for i := range a.board.Tasks() {
			task := a.board.Tasks()[i]
			task.Project = projectName
			a.board.UpdateTask(task.Name, task.Description, task.Status, task.Project, task.Id)
		}

		a.board.GetProjectAndTasks(projectName)

		for i := range statuses {
			if i < len(oldStatuses) && oldStatuses[i] != statuses[i] {
				fmt.Println("old: ", oldStatuses[i])
				fmt.Println("new: ", statuses[i])
				for j := range a.board.TasksByStatus()[oldStatuses[i]] {
					task := a.board.TasksByStatus()[oldStatuses[i]][j]
					task.Status = statuses[i]
					a.board.UpdateTask(task.Name, task.Description, task.Status, task.Project, task.Id)
				}
			}
		}

		// a.lastProjectName = string(a.inputs[0].Buffer)
		for i := range a.inputs {
			a.inputs[i].Buffer = []rune{}
		}
	}

}
