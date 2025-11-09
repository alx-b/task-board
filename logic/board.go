package logic

import (
	"fmt"
)

type FullStorage interface {
	StorageProject
	StorageTask
}

// Board
// store:    interface to Database
// project:  currently selected project
// tasks:    tasks under currently selected project
type Board struct {
	store         FullStorage
	project       Project
	tasks         []Task
	tasksByStatus map[string][]Task
}

// NewBoard init Board with storage
func NewBoard(store FullStorage) Board {
	return Board{
		store: store,
	}
}

func (b *Board) Tasks() []Task {
	return b.tasks
}

func (b *Board) Project() Project {
	return b.project
}

func (b *Board) TasksByStatus() map[string][]Task {
	return b.tasksByStatus
}

// GetProjectAndTasks takes project's name to fetch project and tasks info
func (b *Board) GetProjectAndTasks(projectName string) (Project, []Task) {
	b.project = b.store.GetProject(projectName)
	b.tasks = b.store.GetTasks(projectName)
	b.tasksByStatus = b.splitTasksByStatuses()

	return b.project, b.tasks
}

// SplitTasksByStatuses group Board.tasks by their status
func (b *Board) splitTasksByStatuses() map[string][]Task {
	tasksByStatus := map[string][]Task{}
	for _, task := range b.tasks {
		tasksByStatus[task.Status] = append(tasksByStatus[task.Status], task)
	}
	b.tasksByStatus = tasksByStatus

	return tasksByStatus
}

// GetPreviousStatus returns previous status or empty string
func (b *Board) GetPreviousStatus(task Task) string {
	for i, status := range b.project.Statuses {
		if task.Status == status && i > 0 {
			return b.project.Statuses[i-1]
		}
	}

	return task.Status
}

func (b *Board) GetNextStatus(task Task) string {
	for i, status := range b.project.Statuses {
		if task.Status == status && i < len(b.project.Statuses)-1 {
			return b.project.Statuses[i+1]
		}
	}

	return task.Status
}

// ChangeTaskToPreviousStatus update task to previous status
func (b *Board) ChangeTaskToPreviousStatus(task Task) Task {
	newStatus := b.GetPreviousStatus(task)
	if task.Status == newStatus {
		return task
	}
	task.Status = newStatus
	b.UpdateTask(task.Name, task.Description, task.Status, task.Project, task.Id)
	b.GetProjectAndTasks(b.project.Name)

	return task
}

// ChangeTaskToNextStatus update task to next status
func (b *Board) ChangeTaskToNextStatus(task Task) Task {
	newStatus := b.GetNextStatus(task)
	if task.Status == newStatus {
		return task
	}
	task.Status = newStatus
	b.UpdateTask(task.Name, task.Description, task.Status, task.Project, task.Id)
	b.GetProjectAndTasks(b.project.Name)

	return task
}

// GetPossibleStatusForProject simple getter function for statuses of project
func (b *Board) GetPossibleStatusForProject() []string {
	return b.project.Statuses
}

// UpdateTask update task to database
func (b *Board) UpdateTask(name, description, status, project string, id int) error {
	updatedTask := NewTask(name, description, status, project)
	updatedTask.Id = id
	err := b.store.UpdateTask(updatedTask)
	if err != nil {
		fmt.Println("UpdateTask error: ", err)
	}

	return nil
}

// UpdateProject update project to database
func (b *Board) UpdateProject(name string, statuses []string, id int) error {
	project := NewProject(name, statuses)
	project.Id = id
	err := b.store.UpdateProject(project)
	if err != nil {
		fmt.Println("UpdateProject error: ", err)
	}

	return nil
}

// SaveTask write task to database
func (b *Board) SaveTask(name, description, project string) error {
	task := NewTask(name, description, b.project.Statuses[0], project)
	err := b.store.AddTask(task)
	if err != nil {
		fmt.Println("AddTask error: ", err)
	}

	return nil
}

// SaveProject write project to database
func (b *Board) SaveProject(name string, statuses []string) error {
	project := NewProject(name, statuses)
	err := b.store.AddProject(project)
	if err != nil {
		fmt.Println("AddProject error: ", err)
	}

	return nil
}

// DeleteProject remove project and its tasks from database
func (b *Board) DeleteProject(projectName string) error {
	err := b.store.DeleteProject(projectName)

	if err != nil {
		fmt.Println("DeleteProject error: ", err)
	}

	err = b.store.DeleteTasksFromProject(projectName)

	if err != nil {
		fmt.Println("DeleteProject delete tasks error: ", err)
	}

	return nil
}

func (b *Board) DeleteTask(id int) error {
	err := b.store.DeleteTask(id)
	if err != nil {
		fmt.Println("DeleteTask error: ", err)
	}

	return nil
}

// GetProjectNames fetch all projects and gather their names
func (b *Board) GetProjectNames() []string {
	projectNames := []string{}
	projects := b.store.GetProjects()
	for i := range projects {
		projectNames = append(projectNames, projects[i].Name)
	}

	return projectNames
}
