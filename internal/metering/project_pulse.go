package metering

import (
	"errors"
	"time"
)

// ProjectPeriod covers two adjoining half-open windows. Days=0 compares
// rolling 24h windows. Whole local days exclude the unfinished day.
type ProjectPeriod struct {
	Days                  int
	Previous, From, Until int64
}

func ProjectPeriods(now time.Time, days int) (ProjectPeriod, error) {
	var p ProjectPeriod
	switch days {
	case 0:
		end := now.UnixMilli() + 1
		p = ProjectPeriod{days, end - 2*86400000, end - 86400000, end}
	case 7, 30:
		end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		p = ProjectPeriod{days, end.AddDate(0, 0, -2*days).UnixMilli(), end.AddDate(0, 0, -days).UnixMilli(), end.UnixMilli()}
	default:
		return p, errors.New("请选择近 24 小时、7 天或 30 天")
	}
	if p.Previous < 0 {
		return ProjectPeriod{}, errors.New("请选择有效日期")
	}
	return p, nil
}

// ProjectPulse keeps observed totals even when coverage is too low for
// arithmetic. Nil conveys a missing comparison, including an absent period.
type ProjectPulse struct {
	Before, After Usage
	Tokens        *TokenMovement
	CostDelta     *float64
}

type TokenMovement struct {
	Delta int64
	// Holding the old mean fixed first makes the two contributions additive.
	Volume, PerRequest float64
}

func (p *ProjectPulse) Compare() {
	a, b := p.Before, p.After
	p.Tokens, p.CostDelta = nil, nil
	if a.Requests == 0 || b.Requests == 0 {
		return
	}
	if a.Priced == a.Requests && b.Priced == b.Requests {
		delta := b.Cost - a.Cost
		p.CostDelta = &delta
	}
	if a.Known != a.Requests || b.Known != b.Requests {
		return
	}
	before := a.Input + a.Output
	delta := b.Input + b.Output - before
	volume := float64(b.Requests-a.Requests) * float64(before) / float64(a.Requests)
	p.Tokens = &TokenMovement{Delta: delta, Volume: volume, PerRequest: float64(delta) - volume}
}
