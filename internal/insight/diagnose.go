package insight

// diagnose.go 根据历史记录提示重复工具调用、失败聚集和输入增长，只诊断不自动切换模型。

// 同一调用在历史中重复出现只算一次；新调用的参数和结果均相同才提示可能浪费。
type scope struct {
	recent   map[string][]int64 // 相同工具动作在时间窗口内出现的请求时间
	failures []int64            // 窗口内的失败时间
	previous int64              // 上一条已知输入 Token
	sampled  bool               // 是否已有上一条可比较的输入
	ids      map[string]bool    // 本范围内已经出现过的工具调用 ID
	actions  map[string]bool    // 已经出现过的参数+结果组合
}

// Diagnose 在内存中为历史记录填写诊断提示，不修改持久化内容。
func Diagnose(rows []Event) {
	type source struct {
		group, account, client string
		provider               int64
	}
	scopes := map[source]*scope{}
	for i := len(rows) - 1; i >= 0; i-- {
		r := &rows[i]
		// 同一会话和任务内比较。没有会话也没有任务时，每条请求单独成组，避免误判重复。
		key := r.Session + "|" + r.Task.ID
		if key == "|" {
			key = r.ID
		}
		slot := source{key, r.AccountRef, r.Client, r.Provider}
		s := scopes[slot]
		if s == nil {
			s = &scope{recent: map[string][]int64{}, ids: map[string]bool{}, actions: map[string]bool{}}
			scopes[slot] = s
		}
		if r.Status >= 500 {
			s.failures = window(s.failures, r.At)
			if len(s.failures) >= 3 {
				r.Alert = "五分钟内连续三次上游或网关错误"
			}
		} else {
			s.failures = nil
		}
		if r.Known {
			if s.sampled {
				r.Growth = r.Input - s.previous
			}
			s.sampled = true
			s.previous = r.Input
		}
		for _, t := range r.Tools {
			if s.ids[t.ID] {
				r.Carried++
				continue
			}
			s.ids[t.ID] = true
			r.NewTools++
			if t.Action == "" {
				continue
			}
			k := t.Action + ":" + t.Result
			if s.actions[k] {
				r.Repeats++
				r.RepeatedBytes += t.Bytes
			}
			s.actions[k] = true
			// 同一轮批量发出的工具只算一轮；三次不同请求才可能构成跨轮循环。
			dates := s.recent[k]
			if len(dates) == 0 || dates[len(dates)-1] != r.At {
				dates = window(dates, r.At)
				s.recent[k] = dates
				if len(dates) >= 3 {
					r.Alert = "五分钟内三轮出现相同参数和结果 · " + t.Name
				}
			}
		}
	}
}

func window(dates []int64, now int64) []int64 {
	dates = append(dates, now)
	for len(dates) > 3 || now-dates[0] > 300000 {
		dates = dates[1:]
	}
	return dates
}
