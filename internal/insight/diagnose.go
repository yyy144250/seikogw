package insight

// 同一调用在历史中重复出现只算一次；新调用的参数和结果均相同才提示可能浪费。
type scope struct {
	previous     int64
	sampled      bool
	ids, actions map[string]bool
}

func Diagnose(rows []Event) {
	scopes := map[string]*scope{}
	for i := len(rows) - 1; i >= 0; i-- {
		r := &rows[i]
		key := r.Session + "|" + r.Task.ID
		if key == "|" {
			key = r.ID
		}
		s := scopes[key]
		if s == nil {
			s = &scope{ids: map[string]bool{}, actions: map[string]bool{}}
			scopes[key] = s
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
		}
	}
}
