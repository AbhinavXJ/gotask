package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type Task struct {
	Id          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

type TaskManager struct {
	tasks   []Task
	Storage Storage
}

type Storage interface {
	Save(tasks []Task) error
	Load() ([]Task, error)
}

type FileStorage struct {
}

func (ms *FileStorage) Save(tasks []Task) error {
	output, err1 := json.MarshalIndent(tasks, "", " ")

	if err1 != nil {
		return err1
	}

	err2 := os.WriteFile("tasksInMemory.json", output, 0644)

	return err2
}
func (ms *FileStorage) Load() ([]Task, error) {
	output, err1 := os.ReadFile("tasksInMemory.json")

	if err1 != nil {
		return nil, err1
	}
	var tasks []Task
	err2 := json.Unmarshal(output, &tasks)

	return tasks, err2
}

type MemoryStorage struct {
	data []Task
}

func (ms *MemoryStorage) Save(tasks []Task) error {
	ms.data = tasks
	return nil
}
func (ms *MemoryStorage) Load() ([]Task, error) {

	return ms.data, nil
}

func newTaskManager(store Storage) *TaskManager {
	tasks, _ := store.Load()
	return &TaskManager{
		tasks:   tasks,
		Storage: store,
	}
}

func (tm *TaskManager) saveTasks() error {
	return tm.Storage.Save(tm.tasks)
}

func (tm *TaskManager) loadTasks() ([]Task, error) {
	tasks, err := tm.Storage.Load()

	return tasks, err
}

func (tm *TaskManager) addTask(t Task) {
	tm.tasks = append(tm.tasks, t)
	tm.saveTasks()
}
func (tm *TaskManager) deleteTask(x int) {
	index := -1
	for i, v := range tm.tasks {
		if v.Id == x {
			index = i
		}
	}
	nums := tm.tasks
	tm.tasks = append(nums[:index], nums[index+1:]...)
	tm.saveTasks()

}
func (tm *TaskManager) markCompleted(x int) {
	for i, _ := range tm.tasks {
		if tm.tasks[i].Id == x {
			tm.tasks[i].Completed = true
		}
	}
	tm.saveTasks()
}
func (tm *TaskManager) listTasks() {
	for i, _ := range tm.tasks {
		tm.tasks[i].printTaskStatus()
	}
}

//	func (t *Task) markCompleted() {
//		t.completed = true
//	}
//
//	func (t *Task) isTaskDone() bool {
//		if t.completed {
//			return true
//		} else {
//			return false
//		}
//	}
func (t Task) printTaskStatus() {
	if t.Completed {
		fmt.Printf("✅ task %d, %s, %s", t.Id, t.Title, t.Description)
	} else {
		fmt.Printf("❌ task %d, %s, %s", t.Id, t.Title, t.Description)

	}
	fmt.Println()
}

// // on direct slice operations
// func addTasks(t Task) []Task {
// 	tasks = append(tasks, t)

// 	return tasks
// }

// func listTasks(tasks []Task) {
// 	for i, _ := range tasks {
// 		tasks[i].printTaskStatus()
// 	}
// }

func main() {
	// task1 := Task{
	// 	1,
	// 	"gaming",
	// 	"hola amigo",
	// 	true,
	// }
	// task2 := Task{
	// 	2,
	// 	"dancing",
	// 	"khatta flow",
	// 	false,
	// }
	// task3 := Task{
	// 	3,
	// 	"coding",
	// 	"No Cap",
	// 	false,
	// }

	title := flag.String("title", "basic", "title of the task")
	description := flag.String("desc", "nil description", "description of the task")

	deleteID := flag.Int("delete", 0, "id to be deleted")
	listTasks := flag.Bool("list", false, "list of all tasks")

	markCompleted := flag.Int("done", 0, "id of task completed")

	flag.Parse()

	tm := newTaskManager(&FileStorage{})

	// tm.addTask(task1)
	// tm.addTask(task2)
	// tm.addTask(task3)

	if *listTasks {
		tm.listTasks()
	} else if *deleteID != 0 {
		tm.deleteTask(*deleteID)
	} else if *markCompleted != 0 {
		tm.markCompleted(*markCompleted)
	} else if *title != "" {
		id := 1
		if len(tm.tasks) > 0 {
			id = tm.tasks[len(tm.tasks)-1].Id + 1
		}

		task := Task{
			id,
			*title,
			*description,
			false,
		}
		tm.addTask(task)
	}

}
