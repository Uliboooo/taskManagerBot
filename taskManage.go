package main

import (
	"strings"
	"time"
)

type Status int

const (
	Ready Status = iota
	Scheduled
	Reqorded
	Editing
	Edited
	ReadyForPublish
	Published
	Discard
)

func (s Status) String() string {
	switch s {
	case Ready:
		return "ネタ未完"
	case Scheduled:
		return "収録予定は決定済み"
	case Reqorded:
		return "収録済み"
	case Editing:
		return "編集中"
	case Edited:
		return "編集ずみ"
	case ReadyForPublish:
		return "公開予定が決定"
	case Published:
		return "公開ずみ"
	case Discard:
		return "破棄"
	default:
		return "???"
	}
}

func Str2Status(s string) Status {
	switch strings.ToLower(s) {
	case "ready":
		return Ready
	case "scheduled":
		return Scheduled
	case "reqorded":
		return Reqorded
	case "editing":
		return Editing
	case "edited":
		return Edited
	case "readypublish":
		return ReadyForPublish
	case "published":
		return Published
	case "discard":
		return Discard
	default:
		return Discard
	}
}

// func GetNextStatuss(current Status) (Status, bool) {
// 	switch current {
// 	case Ready:
// 		return Scheduled, true
// 	case Scheduled:
// 		return Recorded, true
// 	case Recorded:
// 		return Editing, true
// 	case Editing:
// 		return Edited, true
// 	case Edited:
// 		return ReadyForPublish, true
// 	case ReadyForPublish:
//
// 		return Published, true
// 	case Published:
//
// 		return current, false
// 	case Discard:
// 		return current, false
// 	default:
//
// 		return current, false
// 	}
// }

func GetNextStatus(current Status) Status {
	switch current {
	case Ready:
		return Scheduled
	case Scheduled:
		return Reqorded
	case Reqorded:
		return Editing
	case Editing:
		return Edited
	case Edited:
		return ReadyForPublish
	case ReadyForPublish:
		return Published
	default:
		return current
	}
}

type Task struct {
	name   string
	due    *time.Time
	status Status
}

func NewTask(name string, due *time.Time) *Task {
	newTask := Task{
		name:   name,
		due:    due,
		status: 0,
	}

	return &newTask
}

func (task *Task) ChangeName(name string) {
	task.name = name
}

func (task *Task) IsOverDue() bool {
	current := time.Now()
	if task.due != nil {
		return current.After(*task.due)
	}
	return false
}

func (task *Task) UpdateStatus() {
	task.status = GetNextStatus(task.status)
}

func (task *Task) ChangeStatus(st Status) {
	task.status = st
}

type Tasks struct {
	tasks []*Task
}

func InitTaskLst() *Tasks {
	return &Tasks{
		tasks: []*Task{},
	}
}

func (tasks *Tasks) AddTask(newTask *Task) {
	if newTask != nil {
		tasks.tasks = append(tasks.tasks, newTask)
	}
}

// ParsemdForTaskGene only parse args. not include command name.
func ParsemdForTaskGene(args []string) (string, Status) {
	var name string
	var status Status
	if len(args) < 3 {
		name = args[0]
		status = Str2Status(args[1])
	}
	return name, status
}
