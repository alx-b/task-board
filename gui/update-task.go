package gui

import (
	"fmt"

	"github.com/aarzilli/nucular"

	"github.com/alx-b/task-board/logic"
)

func (a *App) updateTaskPage(w *nucular.Window) {
	w.Row(24).StaticScaled(150, 0)
	if w.ButtonText("Back") {
		notUpdatedTask := a.selectedTask
		a.board.GetProjectAndTasks(a.choices[a.selectedIndex])
		for i := range a.board.TasksByStatus()[notUpdatedTask.Status] {
			if a.board.TasksByStatus()[notUpdatedTask.Status][i].Id == notUpdatedTask.Id {
				a.selectedTask = &a.board.TasksByStatus()[notUpdatedTask.Status][i]
			}
		}
		a.inputDisabled.Buffer = []rune(a.selectedTask.Description)
		for i := range a.inputs {
			a.inputs[i].Buffer = []rune{}
		}

		a.page = DETAIL_TASK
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
	if w.ButtonText("Update") {
		fmt.Println("id: ", a.selectedTask.Id)
		fmt.Println("name: ", string(a.inputs[0].Buffer))
		fmt.Println("description: ", string(a.inputs[1].Buffer))
		fmt.Println("status: ", a.selectedTask.Status)
		fmt.Println("project: ", a.selectedTask.Project)

		err := a.board.UpdateTask(
			logic.Task{
				Id:          a.selectedTask.Id,
				Name:        string(a.inputs[0].Buffer),
				Description: string(a.inputs[1].Buffer),
				Status:      a.selectedTask.Status,
				Project:     a.selectedTask.Project,
			},
		)
		if err != nil {
			fmt.Println("UpdateTask error: ", err)
		}
		for i := range a.inputs {
			a.inputs[i].Buffer = []rune{}
		}
	}
}
