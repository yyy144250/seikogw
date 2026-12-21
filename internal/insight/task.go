package insight

import (
	"errors"
	"github.com/google/uuid"
	"strings"
	"sync"
)

type Task struct{ ID, Name string }
type Tracker struct {
	Sink Sink
	mu   sync.Mutex
	task Task
}

func (t *Tracker) Current() Task { t.mu.Lock(); defer t.mu.Unlock(); return t.task }
func (t *Tracker) Set(name string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	name = strings.TrimSpace(name)
	if len(name) > 200 {
		return errors.New("任务名称过长")
	}
	if name == "" {
		t.task = Task{}
		return nil
	}
	if t.task.ID != "" {
		return errors.New("请先结束当前任务")
	}
	t.task = Task{ID: uuid.NewString(), Name: name}
	return nil
}

// 在请求开始时锁定归属，流结束后切换任务也不会把消耗记到另一个任务。
func (t *Tracker) Begin(e *Event) error { e.Task = t.Current(); return nil }
func (t *Tracker) Record(e Event)       { t.Sink.Record(e) }
