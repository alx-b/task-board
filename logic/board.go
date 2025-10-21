package logic

import "fmt"

type FullStorage interface {
	StorageProject
	StorageTask
}

type Board struct {
	store   FullStorage
	project Project
	tasks   []Task
}

func NewBoard(store FullStorage, projectName string) Board {
	project := store.GetProject(projectName)
	tasks := store.GetTasks(projectName)

	return Board{
		store:   store,
		project: project,
		tasks:   tasks,
	}
}

func (b *Board) GetProjectAndTasks(projectName string) (Project, []Task) {
	b.project = b.store.GetProject(projectName)
	b.tasks = b.store.GetTasks(projectName)

	return b.project, b.tasks
}

func (b *Board) SplitTasksByStatuses() map[string][]Task {
	tasksByStatus := map[string][]Task{}
	for _, task := range b.tasks {
		tasksByStatus[task.Status] = append(tasksByStatus[task.Status], task)
	}

	return tasksByStatus
}

func (b *Board) ChangeTaskToPreviousStatus(index int) Task {
	for i, status := range b.project.Statuses {
		if b.tasks[index].Status == status {
			if i > 0 {
				b.tasks[index].Status = b.project.Statuses[i-1]
			}
			break
		}
	}

	return b.tasks[index]
}

func (b *Board) ChangeTaskToNextStatus(index int) Task {
	for i, status := range b.project.Statuses {
		if b.tasks[index].Status == status {
			if i < len(b.project.Statuses)-1 {
				b.tasks[index].Status = b.project.Statuses[i+1]
			}
			break
		}
	}

	return b.tasks[index]
}

func (b *Board) UpdateTask(task Task) error {
	err := b.store.UpdateTask(task)
	if err != nil {
		fmt.Println("UpdateTask error: ", err)
	}

	return nil
}
