package awp

import (
	"fmt"
	"sort"
	"strings"
)

type AddTaskOptions struct {
	ID, Title, Priority, Role, Objective string
	Acceptance                           []string
}

func (p *Project) AddTask(opts AddTaskOptions) (Task, error) {
	if opts.ID == "" || opts.Title == "" || opts.Objective == "" {
		return Task{}, fmt.Errorf("task ID, title, and objective are required")
	}
	if !validTaskID(opts.ID) {
		return Task{}, fmt.Errorf("task ID must start with TASK- and use letters, digits, dot, underscore, or hyphen")
	}
	if opts.Priority == "" {
		opts.Priority = "P2"
	}
	if opts.Role == "" {
		opts.Role = "developer"
	}
	var tasks TaskList
	if err := p.Load(".ai/TASKS.yaml", &tasks); err != nil {
		return Task{}, err
	}
	if _, err := FindTask(&tasks, opts.ID); err == nil {
		return Task{}, fmt.Errorf("task %s already exists", opts.ID)
	}
	now := Now()
	task := Task{ID: opts.ID, Title: opts.Title, Status: "planned", Priority: strings.ToUpper(opts.Priority), Role: opts.Role, Objective: opts.Objective, Acceptance: nonNil(opts.Acceptance), Dependencies: []string{}, CreatedAt: now, UpdatedAt: now}
	if task.Priority != "P0" && task.Priority != "P1" && task.Priority != "P2" && task.Priority != "P3" {
		return Task{}, fmt.Errorf("priority must be P0, P1, P2, or P3")
	}
	tasks.Tasks = append(tasks.Tasks, task)
	sort.Slice(tasks.Tasks, func(i, j int) bool { return tasks.Tasks[i].ID < tasks.Tasks[j].ID })
	var status Status
	if err := p.Load(".ai/STATUS.yaml", &status); err != nil {
		return Task{}, err
	}
	if status.ActiveTask == nil {
		status.ActiveTask = &task.ID
	}
	status.UpdatedAt = now
	status.Summary = "Task " + task.ID + " is ready to start."
	status.NextActions = []string{"Run reporelay start for " + task.ID + "."}
	taskData, _ := Encode(tasks)
	statusData, _ := Encode(status)
	if err := p.Apply(map[string][]byte{".ai/TASKS.yaml": taskData, ".ai/STATUS.yaml": statusData}); err != nil {
		return Task{}, err
	}
	return task, nil
}

func validTaskID(id string) bool {
	if !strings.HasPrefix(id, "TASK-") || len(id) == 5 {
		return false
	}
	for _, r := range id[5:] {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

func (p *Project) TaskLines() ([]string, error) {
	var tasks TaskList
	if err := p.Load(".ai/TASKS.yaml", &tasks); err != nil {
		return nil, err
	}
	lines := make([]string, 0, len(tasks.Tasks))
	for _, task := range tasks.Tasks {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s\t%s", task.ID, task.Status, task.Role, task.Title))
	}
	return lines, nil
}

func (p *Project) CompleteTask(id string) error {
	var tasks TaskList
	if err := p.Load(".ai/TASKS.yaml", &tasks); err != nil {
		return err
	}
	task, err := FindTask(&tasks, id)
	if err != nil {
		return err
	}
	if task.Status != "review" {
		return fmt.Errorf("task %s must be in review before completion", id)
	}
	task.Status = "completed"
	task.UpdatedAt = Now()
	var status Status
	if err := p.Load(".ai/STATUS.yaml", &status); err != nil {
		return err
	}
	status.UpdatedAt = Now()
	status.Summary = "Task " + id + " is completed."
	status.NextActions = []string{}
	if status.ActiveTask != nil && *status.ActiveTask == id {
		status.ActiveTask = nil
	}
	taskData, _ := Encode(tasks)
	statusData, _ := Encode(status)
	return p.Apply(map[string][]byte{".ai/TASKS.yaml": taskData, ".ai/STATUS.yaml": statusData})
}
