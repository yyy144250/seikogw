package insight

// task.go 跟踪用户手动开启的任务，并在次数或金额超限时拒绝后续请求。

import (
	"errors"
	"github.com/google/uuid"
	"math"
	"strings"
	"sync"
)

type Task struct {
	ID        string  // 任务唯一 ID。未开启任务时为空
	Name      string  // 用户填写的任务名称
	Limit     int     // 请求次数上限。0 表示不限制次数
	Used      int     // 已受理的请求次数，含失败请求
	USD       float64 // 金额上限，美元。0 表示不限制金额
	Spent     float64 // 已结算的估算费用
	Uncertain bool    // 出现无法准确计价或发生重试后，停止继续按金额放行
}
type Tracker struct {
	Sink     Sink       // 结算后把事件交给历史写入队列
	mu       sync.Mutex // 保护任务计数和金额预留
	task     Task       // 当前任务
	reserved string     // 正在等待结算的请求 ID。金额预算同一时刻只允许一笔在途请求
}

// Current 返回当前任务快照。
func (t *Tracker) Current() Task { t.mu.Lock(); defer t.mu.Unlock(); return t.task }

// Set 开启或结束不计预算的任务。
func (t *Tracker) Set(name string) error { return t.Budget(name, 0, 0) }

// Budget 开启带次数或金额上限的任务。名称为空时清除当前任务。
func (t *Tracker) Budget(name string, limit int, usd float64) error {
	if limit < 0 || usd < 0 || math.IsNaN(usd) || math.IsInf(usd, 0) {
		return errors.New("预算须为非负有限数")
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

// NewRun isolates reservations and settlement while keeping one shared history sink.
func NewRun(s Sink, name string, limit int, usd float64) (*Tracker, error) {
	if strings.TrimSpace(name) == "" || s == nil {
		return nil, errors.New("任务需要名称和计量记录")
	}
	t := &Tracker{Sink: s}
	if err := t.Budget(name, limit, usd); err != nil {
		return nil, err
	}
	return t, nil
}

// Extend only changes the observed request cap. Retried actions cannot add twice.
func (t *Tracker) Extend(id string, expected, delta int) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if id == "" || id != t.task.ID || expected <= 0 || t.task.Limit != expected {
		return errors.New("任务或次数上限已变化，请刷新后重试")
	}
	if delta <= 0 || delta > math.MaxInt-expected {
		return errors.New("追加次数无效")
	}
	t.task.Limit += delta
	return nil
}

// Begin 在请求开始时锁定任务归属。流结束后切换任务，也不会把消耗记到另一个任务。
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
		// 金额预算同一时刻只放行一笔，等结算后再决定是否继续。
		if t.reserved != "" {
			return errors.New("waiting for task cost settlement")
		}
		t.reserved = e.ID
	}
	v.Used++
	return nil
}

// Record 结算任务费用。只有成功预留的请求才能释放占位，避免被拒请求误释放别人的预留。
func (t *Tracker) Record(e Event) {
	t.mu.Lock()
	if t.reserved != "" && t.reserved == e.ID {
		t.reserved = ""
		// 无法计价或发生过重试时，费用可能偏低，后续金额预算停止放行。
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
