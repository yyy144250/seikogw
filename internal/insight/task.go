package insight

import (
	"errors"
	"github.com/google/uuid"
	"strings"
	"sync"
)

type Task struct {
	ID, Name    string
	Limit, Used int
	USD, Spent  float64
	Uncertain   bool
}
type Tracker struct {
	Sink     Sink
	mu       sync.Mutex
	task     Task
	reserved string
}

func (t *Tracker) Current() Task         { t.mu.Lock(); defer t.mu.Unlock(); return t.task }
func (t *Tracker) Set(name string) error { return t.Budget(name, 0, 0) }
func (t *Tracker) Budget(name string, limit int, usd float64) error {
	if limit < 0 || usd < 0 {
		return errors.New("预算不能是负数")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	name = strings.TrimSpace(name)
	if len(name) > 200 {
		return errors.New("任务名称过长")
	}
	if name == "" {
		t.reserved = ""
		t.task = Task{}
		return nil
	}
	if t.task.ID != "" {
		return errors.New("请先结束当前任务")
	}
	t.task = Task{ID: uuid.NewString(), Name: name, Limit: limit, USD: usd}
	return nil
}

// 在请求开始时锁定归属，流结束后切换任务也不会把消耗记到另一个任务。
func (t *Tracker) Begin(e *Event) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	v := &t.task
	e.Task = *v
	if v.ID == "" {
		return nil
	}
	if v.Limit > 0 && v.Used >= v.Limit {
		return errors.New("task request limit reached")
	}
	if v.USD > 0 {
		if v.Uncertain || v.Spent >= v.USD {
			return errors.New("task spend unknown or threshold reached")
		}
		if t.reserved != "" {
			return errors.New("waiting for task cost settlement")
		}
		t.reserved = e.ID
	}
	v.Used++
	return nil
}

// 只有成功预留的请求才能结算，避免并发被拒的请求释放别人的占位。
func (t *Tracker) Record(e Event) {
	t.mu.Lock()
	if t.reserved != "" && t.reserved == e.ID {
		t.reserved = ""
		if !e.Priced || e.Attempts > 1 {
			t.task.Uncertain = true
		}
	}
	if e.Task.ID != "" && t.task.ID == e.Task.ID && e.Priced {
		t.task.Spent += e.Cost
	}
	t.mu.Unlock()
	t.Sink.Record(e)
}
