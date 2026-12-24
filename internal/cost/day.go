// Package cost reconciles local, user-supplied summaries. No database, tokens,
// provider client or network access is needed.
package cost

import (
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"time"

	"github.com/yyy144250/seikogw/internal/deviceusage"
)

type Report struct {
	Day       string   `json:"utcDay"`
	Exits     int      `json:"exits"`
	Requests  int64    `json:"requests"`
	Known     int64    `json:"known"`
	Tokens    int64    `json:"reportedTokens"`
	Priced    int64    `json:"priced"`
	Estimated *float64 `json:"pricedSubtotalUSD"`
	Bill      *float64 `json:"billUSD,omitempty"`
	Gap       *float64 `json:"billMinusPricedUSD,omitempty"`
}

func Reconcile(input []io.Reader, bill *float64) (Report, error) {
	if len(input) < 1 || len(input) > 32 {
		return Report{}, errors.New("请选择 1 到 32 份用量摘要")
	}
	if bill != nil && (*bill < 0 || math.IsNaN(*bill) || math.IsInf(*bill, 0)) {
		return Report{}, errors.New("账单金额必须是非负有限数")
	}
	var day string
	snapshots := deviceusage.Day{}
	type key struct {
		exit     string
		revision int64
	}
	seen := map[key][]deviceusage.Bucket{}
	for i, r := range input {
		data, err := io.ReadAll(io.LimitReader(r, (1<<20)+1))
		if err != nil || len(data) > 1<<20 {
			return Report{}, fmt.Errorf("第 %d 份摘要读取失败或超过 1 MiB", i+1)
		}
		s, err := deviceusage.ParseSnapshot(data)
		if err != nil {
			return Report{}, fmt.Errorf("第 %d 份摘要格式错误", i+1)
		}
		if i == 0 {
			if _, err := time.Parse(time.DateOnly, s.Day); err != nil {
				return Report{}, errors.New("UTC 日期无效")
			}
			day = s.Day
		}
		if _, err := snapshots.Merge(day, s); err != nil {
			return Report{}, err
		}
		k := key{s.Exit, s.Revision}
		if old, ok := seen[k]; ok && !slices.Equal(old, s.Buckets) {
			return Report{}, errors.New("同一出口相同版本的摘要内容冲突")
		}
		seen[k] = s.Buckets
	}
	// Deterministic summation even if files are supplied in a different order.
	totals := snapshots.Report(false)
	var ids []string
	for id := range totals {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var t deviceusage.Totals
	for _, id := range ids {
		t.Add(totals[id])
	}
	result := Report{Day: day, Exits: len(ids), Requests: t.Requests, Known: t.Known, Tokens: t.Tokens, Priced: t.Priced, Bill: bill}
	if t.Priced > 0 {
		result.Estimated = &t.Cost
		if bill != nil {
			gap := *bill - t.Cost
			result.Gap = &gap
		}
	}
	return result, nil
}
